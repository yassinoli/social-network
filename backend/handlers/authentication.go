package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func (app *App) LoginHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	type loginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Invalid request body"})
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Password = strings.TrimSpace(req.Password)

	if req.Email == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Email and password are required"})
		return
	}

	var id_db string
	var email_db string
	var firstName_db string
	var lastName_db string
	var dateOfBirth_db string
	var avatarPath_db sql.NullString
	var nickname_db sql.NullString
	var aboutMe_db sql.NullString
	var isPrivate_db bool
	var passwordHash string
	err := app.DB.QueryRow("SELECT id,email,first_name,last_name,date_of_birth,avatar_path,nickname,about_me,is_private, password_hash FROM users WHERE email = ?", req.Email).Scan(&id_db, &email_db, &firstName_db, &lastName_db, &dateOfBirth_db, &avatarPath_db, &nickname_db, &aboutMe_db, &isPrivate_db, &passwordHash)
	if err != nil {
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Invalid email or password"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Database error"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Invalid email or password"})
		return
	}

	// Generate and store session token, set cookie
	sessionToken := uuid.New().String()
	sessionExpiration := time.Now().Add(24 * time.Hour)

	_, err = app.DB.Exec("UPDATE users SET session_token = ?, session_expiration = ? WHERE id = ?", sessionToken, sessionExpiration, id_db)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to create session"})
		return
	}

	cookie := &http.Cookie{
		Name:     "session_token",
		Value:    sessionToken,
		Path:     "/",
		Expires:  time.Now().Add(24 * time.Hour), // expires in 1 day
		HttpOnly: true,                           // not accessible via JS
		Secure:   false,                          // set true if using HTTPS
		SameSite: http.SameSiteLaxMode,
	}

	http.SetCookie(w, cookie)

	fmt.Println("Session token set in cookie", sessionToken)

	writeJSON(w, http.StatusOK, map[string]string{
		"id":            id_db,
		"email":         email_db,
		"first_name":    firstName_db,
		"last_name":     lastName_db,
		"date_of_birth": dateOfBirth_db,
		"avatar_path":   avatarPath_db.String,
		"nickname":      nickname_db.String,
		"about_me":      aboutMe_db.String,
		"is_private":    strconv.FormatBool(isPrivate_db),
	})
}

func (app *App) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	type registerRequest struct {
		FirstName   string `json:"first_name"`
		LastName    string `json:"last_name"`
		DateOfBirth string `json:"date_of_birth"`
		AvatarName  string `json:"avatar_name"`
		Email       string `json:"email"`
		AboutMe     string `json:"about_me"`
		Password    string `json:"password"`
		Nickname    string `json:"nickname"`
	}

	var req registerRequest
	var avatarFilePath string

	contentType := r.Header.Get("Content-Type")
	if strings.Contains(contentType, "multipart/form-data") {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Invalid multipart form data"})
			return
		}

		req = registerRequest{
			FirstName:   r.FormValue("first_name"),
			LastName:    r.FormValue("last_name"),
			DateOfBirth: r.FormValue("date_of_birth"),
			Email:       r.FormValue("email"),
			AboutMe:     r.FormValue("about_me"),
			Password:    r.FormValue("password"),
			Nickname:    r.FormValue("nickname"),
		}

		file, header, err := r.FormFile("avatar")
		if err == nil {
			defer file.Close()

			avatarFilePath, err = saveUploadedAvatar(file, header.Filename)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to save avatar"})
				return
			}
			req.AvatarName = avatarFilePath
		}
	} else {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Invalid request body"})
			return
		}
	}

	errors := make(map[string]string)

	// First Name
	req.FirstName = strings.TrimSpace(req.FirstName)
	if req.FirstName == "" {
		errors["first_name"] = "First Name is required"
	} else if match, _ := regexp.MatchString(`^[a-zA-Z]{2,}$`, req.FirstName); !match {
		errors["first_name"] = "First Name must be at least 2 letters (no numbers)"
	}

	// Last Name
	req.LastName = strings.TrimSpace(req.LastName)
	if req.LastName == "" {
		errors["last_name"] = "Last Name is required"
	} else if match, _ := regexp.MatchString(`^[a-zA-Z]{2,}$`, req.LastName); !match {
		errors["last_name"] = "Last Name must be at least 2 letters (no numbers)"
	}

	// Date of Birth
	if req.DateOfBirth == "" {
		errors["date_of_birth"] = "Date of Birth is required"
	} else {
		birth, err := time.Parse("2006-01-02", req.DateOfBirth)
		if err != nil {
			errors["date_of_birth"] = "Invalid date format (YYYY-MM-DD)"
		} else if birth.After(time.Now()) {
			errors["date_of_birth"] = "Date cannot be in the future"
		}
	}

	// Email
	emailRegex := regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Email == "" {
		errors["email"] = "Email is required"
	} else if !emailRegex.MatchString(req.Email) {
		errors["email"] = "Email format is invalid"
	}

	// Password
	req.Password = strings.TrimSpace(req.Password)
	if req.Password == "" {
		errors["password"] = "Password is required"
	} else if len(req.Password) < 6 {
		errors["password"] = "Password must be at least 6 characters"
	} else {
		if match, _ := regexp.MatchString(`[A-Z]`, req.Password); !match {
			errors["password"] = "Must include at least one uppercase letter"
		} else if match, _ := regexp.MatchString(`[0-9]`, req.Password); !match {
			errors["password"] = "Must include at least one number"
		}
	}

	req.Nickname = strings.TrimSpace(req.Nickname)
	req.AboutMe = strings.TrimSpace(req.AboutMe)

	// If errors exist -> return them
	if len(errors) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"errors": errors,
		})
		return
	}

	userID, err := newID()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to create user"})
		return
	}

	passwordHash, err := hashPassword(req.Password)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to secure password"})
		return
	}

	_, err = app.DB.Exec(`
		INSERT INTO users (
			id, email, password_hash, first_name, last_name, date_of_birth, avatar_path, nickname, about_me
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, userID, req.Email, passwordHash, req.FirstName, req.LastName, req.DateOfBirth, nullableString(req.AvatarName), nullableString(req.Nickname), nullableString(req.AboutMe))
	if err != nil {
		if strings.Contains(err.Error(), "users.email") {
			writeJSON(w, http.StatusConflict, map[string]any{
				"errors": map[string]string{"email": "An account with this email already exists"},
			})
			return
		}
		if strings.Contains(err.Error(), "users.nickname") {
			writeJSON(w, http.StatusConflict, map[string]any{
				"errors": map[string]string{"nickname": "This nickname is already taken"},
			})
			return
		}

		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to register user"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"message": "User registered successfully",
	})
}

func (app *App) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get session token from cookie
	cookie, err := r.Cookie("session_token")
	if err != nil {
		if err == http.ErrNoCookie {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Unauthorized"})
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Bad request"})
		return
	}

	sessionToken := cookie.Value

	// Clear session token in database
	_, err = app.DB.Exec("UPDATE users SET session_token = NULL, session_expiration = NULL WHERE session_token = ?", sessionToken)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Failed to logout"})
		return
	}

	// Clear cookie
	clearedCookie := &http.Cookie{
		Name:     "session_token",
		Value:    "",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}

	w.Header().Set("Set-Cookie", clearedCookie.String())

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Logout successful",
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func newID() (string, error) {
	return uuid.NewString(), nil
}

// func hashPassword(password string) (string, error) {
// 	salt := make([]byte, 16)
// 	if _, err := rand.Read(salt); err != nil {
// 		return "", err
// 	}

//		sum := sha256.Sum256(append(salt, []byte(password)...))
//		return fmt.Sprintf("%x:%x", salt, sum), nil
//	}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func saveUploadedAvatar(file io.Reader, originalName string) (string, error) {
	uploadDir := "./uploads/avatars"
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return "", err
	}

	extension := strings.ToLower(filepath.Ext(originalName))
	filenameID, err := newID()
	if err != nil {
		return "", err
	}

	filename := filenameID + extension
	path := filepath.Join(uploadDir, filename)

	dst, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return "", err
	}

	return path, nil
}

func nullableString(value string) sql.NullString {
	if strings.TrimSpace(value) == "" {
		return sql.NullString{}
	}

	return sql.NullString{
		String: value,
		Valid:  true,
	}
}

type ContextKey string

const (
	idG                ContextKey = "id"
	emailG             ContextKey = "email"
	firstNameG         ContextKey = "firstName"
	lastNameG          ContextKey = "lastName"
	dateOfBirthG       ContextKey = "dateOfBirth"
	avatarpathG        ContextKey = "avatarpath"
	nicknameG          ContextKey = "nickname"
	aboutMeG           ContextKey = "aboutMe"
	isPrivateG         ContextKey = "isPrivate"
	sessionTokenG      ContextKey = "sessionToken"
	sessionExpirationG ContextKey = "sessionExpiration"
)

// new middleware to check if user is authenticated based on session token cookie
func (app *App) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// if the request is for login or register, skip authentication
		if r.URL.Path == "/api/login" || r.URL.Path == "/api/register" {
			next.ServeHTTP(w, r)
			return
		}

		// check for session token cookie
		cookie, err := r.Cookie("session_token")
		fmt.Println(cookie)
		fmt.Println(err)
		if err != nil {
			if err == http.ErrNoCookie {
				fmt.Println("No session token cookie found")
				writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Unauthorized"})
				return
			}
			writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Bad request"})
			return
		}
		sessionToken := cookie.Value
		type userData struct {
			id                string
			email             string
			firstName         string
			lastName          string
			dateOfBirth       time.Time
			avatarpath        *string
			nickname          *string
			aboutMe           *string
			isPrivate         bool
			sessionExpiration time.Time
		}
		var tmp userData
		err = app.DB.QueryRow("SELECT id,email,first_name,last_name,date_of_birth,avatar_path , nickname,about_me,is_private, session_expiration FROM users WHERE session_token = ?", sessionToken).Scan(&tmp.id, &tmp.email, &tmp.firstName, &tmp.lastName, &tmp.dateOfBirth, &tmp.avatarpath, &tmp.nickname, &tmp.aboutMe, &tmp.isPrivate, &tmp.sessionExpiration)
		if err != nil {
			if err == sql.ErrNoRows {
				fmt.Println("Invalid session token:", sessionToken)
				writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Unauthorized"})
				return
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Database error"})
			return
		}

		if time.Now().After(tmp.sessionExpiration) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Session expired"})
			return
		}

		// Add user ID to context for use in handlers

		// Add value to context

		ctx := context.WithValue(r.Context(), idG, tmp.id)
		r = r.WithContext(ctx)

		ctx = context.WithValue(r.Context(), emailG, tmp.email)
		r = r.WithContext(ctx)

		ctx = context.WithValue(r.Context(), firstNameG, tmp.firstName)
		r = r.WithContext(ctx)

		ctx = context.WithValue(r.Context(), lastNameG, tmp.lastName)
		r = r.WithContext(ctx)

		ctx = context.WithValue(r.Context(), dateOfBirthG, tmp.dateOfBirth)
		r = r.WithContext(ctx)

		ctx = context.WithValue(r.Context(), avatarpathG, tmp.avatarpath)
		r = r.WithContext(ctx)

		ctx = context.WithValue(r.Context(), nicknameG, tmp.nickname)
		r = r.WithContext(ctx)

		ctx = context.WithValue(r.Context(), aboutMeG, tmp.aboutMe)
		r = r.WithContext(ctx)

		ctx = context.WithValue(r.Context(), isPrivateG, tmp.isPrivate)
		r = r.WithContext(ctx)

		ctx = context.WithValue(r.Context(), sessionTokenG, sessionToken)
		r = r.WithContext(ctx)

		ctx = context.WithValue(r.Context(), sessionExpirationG, tmp.sessionExpiration)
		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}
