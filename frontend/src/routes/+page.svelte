<script>
  import { goto } from '$app/navigation';

  let email = 'mr.haydar.mostafa@gmail.com';
  let password = '12345678A';
  let error = { email: '', password: '' };

  async function handleSubmit() {
    error = { email: '', password: '' };

    let hasError = false;

    // Email regex
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

    if (!email.trim()) {
      error = { ...error, email: 'Email is required' };
      hasError = true;
    } else if (!emailRegex.test(email)) {
      error = { ...error, email: 'Invalid email format' };
      hasError = true;
    }

    if (!password.trim()) {
      error = { ...error, password: 'Password is required' };
      hasError = true;
    } else if (password.length < 6) {
      error = { ...error, password: 'Password must be at least 6 characters' };
      hasError = true;
    }

    if (hasError) return;

    try {
      const response = await fetch('http://localhost:8080/api/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ email, password }),
      });

      if (!response.ok) {
        const data = await response.json();
        error = { ...error, password: data.message || 'Login failed' };
      } else {
        const data = await response.json();
        console.log('Login successful:', data);
        // store user data in localStorage
        localStorage.setItem('user_id', data.id);
        localStorage.setItem('email', data.email);
        localStorage.setItem('first_name', data.first_name);
        localStorage.setItem('last_name', data.last_name);
        localStorage.setItem('is_private', data.is_private);
        localStorage.setItem('avatar_path', data.avatar_path);
        localStorage.setItem('nickname', data.nickname);
        localStorage.setItem('about_me', data.about_me);
        goto(`./home`);
      }
    } catch (err) {
      error = { ...error, email: 'An error occurred. Please try again.' };
    }
  }
</script>

<main>
  <div id="container">
    <div>
      <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="lucide lucide-users w-8 h-8 text-blue-600"
        ><path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"></path>
        <circle cx="9" cy="7" r="4"></circle><path d="M22 21v-2a4 4 0 0 0-3-3.87"></path><path d="M16 3.13a4 4 0 0 1 0 7.75"></path></svg
      >
    </div>
    <h1>Welcome Back</h1>
    <h2>Sign in to your social network account</h2>
    <form on:submit|preventDefault={handleSubmit}>
      <div>
        <label for="email">Email </label>
        <input type="email" id="email" placeholder="john@example.com" bind:value={email} />
        {#if error.email}
          <p class="error">{error.email}</p>
        {/if}
      </div>
      <div>
        <label for="password">Password </label>
        <input type="password" id="password" bind:value={password} />
        {#if error.password}
          <p class="error">{error.password}</p>
        {/if}
      </div>
      <button type="submit">Sign In</button>
    </form>
    <p>Don't have an account? <a href="/register">Sign Up</a></p>
  </div>
</main>

<style>
  /* Reset */
  * {
    box-sizing: border-box;
    margin: 0;
    padding: 0;
    font-family: 'Inter', sans-serif;
  }

  /* Page background */
  main {
    height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
    background: linear-gradient(135deg, #eef2ff 0%, #e0e7ff 40%, #f1f5f9 100%);
  }

  /* Card container */
  #container {
    width: 100%;
    max-width: 420px;
    background: #ffffff;
    padding: 40px 32px;
    border-radius: 16px;
    box-shadow: 0 10px 25px rgba(0, 0, 0, 0.08);
    text-align: center;
  }

  /* Icon circle */
  #container > div:first-child {
    width: 60px;
    height: 60px;
    background: #e0e7ff;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    margin: 0 auto 20px;
  }

  svg {
    width: 28px;
    height: 28px;
    color: #4f46e5;
  }

  /* Titles */
  h1 {
    font-size: 22px;
    font-weight: 700;
    margin-bottom: 6px;
  }

  h2 {
    font-size: 14px;
    color: #6b7280;
    margin-bottom: 24px;
    font-weight: 400;
  }

  /* Form */
  form {
    text-align: left;
  }

  form > div {
    margin-bottom: 16px;
  }

  /* Labels */
  label {
    display: block;
    font-size: 13px;
    margin-bottom: 6px;
    color: #111827;
  }

  /* Inputs */
  input {
    width: 100%;
    padding: 10px 12px;
    border-radius: 8px;
    border: 1px solid #e5e7eb;
    background: #f9fafb;
    font-size: 14px;
    transition: 0.2s;
  }

  input:focus {
    outline: none;
    border-color: #6366f1;
    background: #fff;
    box-shadow: 0 0 0 2px rgba(99, 102, 241, 0.2);
  }

  /* Button */
  button {
    width: 100%;
    margin-top: 10px;
    padding: 12px;
    border: none;
    border-radius: 10px;
    background: #0f172a;
    color: white;
    font-weight: 600;
    cursor: pointer;
    transition: 0.2s;
  }

  button:hover {
    background: #020617;
  }

  /* Bottom text */
  p {
    margin-top: 18px;
    font-size: 14px;
    color: #6b7280;
  }

  a {
    color: #4f46e5;
    text-decoration: none;
    font-weight: 500;
  }

  a:hover {
    text-decoration: underline;
  }
  .error {
    color: #ef4444; /* red */
    font-size: 12px;
    margin-top: 4px;
    font-weight: 500;
  }
</style>
