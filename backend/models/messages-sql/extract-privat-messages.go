package messagessql

import (
	"database/sql"

	"social-network/handlers"
	"social-network/models/structs"
)

type MyApp struct {
	*handlers.App
}

func (app *MyApp) ExtractUserFolowingAndFollowers(userId int) (map[string]structs.User, error) {
	users := make(map[string]structs.User, 0)
	followingRow, err := app.DB.Query(`
       SELECT u.id,
       COALESCE(u.nickname, ''),
       COALESCE(u.avatar_path, '')
       FROM users u
       JOIN followers f 
       ON  u.id = f.following_id
       WHERE f.follower_id = ? 
        `, userId)
	if err != nil {
		if err != sql.ErrNoRows {
			return users, err
		}
	}
	for followingRow.Next() {
		user := structs.User{}
		followingRow.Scan(&user.Id, &user.Username, &user.Avatar)
		users[user.Id] = user
	}

	followersgRow, err := app.DB.Query(`
       SELECT u.id,
       COALESCE(u.nickname, ''),
       COALESCE(u.avatar_path, '')
       FROM users u
       JOIN followers f 
       ON u.id = f.follower_id 
       WHERE f.following_id = ?
        `, userId)
	if err != nil {
		if err != sql.ErrNoRows {
			return users, err
		}
	}
	for followersgRow.Next() {
		user := structs.User{}
		followingRow.Scan(&user.Id, &user.Username, &user.Avatar)
		users[user.Id] = user
	}
	return users, nil
}
