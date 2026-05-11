<script>
  import { goto } from '$app/navigation';

  let First_Name = '';
  let Last_Name = '';
  let Date_of_Birth = '';
  let Avatar_Name = 'No file chosen';
  let Nickname = '';
  let About_Me = '';
  let email = '';
  let password = '';
  /** @type {File | null} */
  let avatarFile = null;
  let isSubmitting = false;
  let submitMessage = '';
  let submitError = '';

  let errors = {
    first_name: '',
    last_name: '',
    date_of_birth: '',
    email: '',
    password: '',
    nickname: '',
    about_me: '',
  };

  function resetMessages() {
    submitMessage = '';
    submitError = '';
  }

  function validate() {
    errors = {
      first_name: '',
      last_name: '',
      date_of_birth: '',
      email: '',
      password: '',
      nickname: '',
      about_me: '',

    };

    if (!First_Name || First_Name.trim() === '') {
      errors.first_name = 'First Name is required';
    } else if (!/^[a-zA-Z\s]{2,20}$/.test(First_Name.trim())) {
      errors.first_name = 'First Name must be between 2 and 20 letters (no numbers)';
    }

    if (!Last_Name || Last_Name.trim() === '') {
      errors.last_name = 'Last Name is required';
    } else if (!/^[a-zA-Z\s]{2,20}$/.test(Last_Name.trim())) {
      errors.last_name = 'Last Name must be between 2 and 20 letters (no numbers)';
    }

    if (!Date_of_Birth) {
      errors.date_of_birth = 'Date of Birth is required';
    } else {
      const today = new Date();
      const birth = new Date(Date_of_Birth);

      if (birth > today) {
        errors.date_of_birth = 'Date cannot be in the future';
      }
    }

    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    if (!email || email.trim() === '') {
      errors.email = 'Email is required';
    }else if (email.trim().length > 50) {
      errors.email = 'Email must be less than 50 characters';
    } else if (!emailRegex.test(email.trim())) {
      errors.email = 'Email format is invalid';
    }

    if (!password) {
      errors.password = 'Password is required';
    } else if (password.length < 6) {
      errors.password = 'Password must be at least 6 characters';
    } else if (!/[A-Z]/.test(password)) {
      errors.password = 'Must include at least one uppercase letter';
    } else if (!/[0-9]/.test(password)) {
      errors.password = 'Must include at least one number';
    }
    if (Nickname && !/^[a-zA-Z0-9_]{2,15}$/.test(Nickname.trim())) {
      errors.nickname = 'Nickname must be 2-15 characters';
    }
    if (About_Me.trim().length > 200) {
      errors.about_me = 'About Me cannot exceed 200 characters';
    }

    return !Object.values(errors).some((entry) => entry !== '');
  }

  /**
   * @param {Event & { currentTarget: EventTarget & HTMLInputElement }} event
   */
  function handleAvatarChange(event) {
    const file = event.currentTarget.files?.[0] ?? null;

    if (file) {
      avatarFile = file;
      Avatar_Name = file.name;
      return;
    }

    avatarFile = null;
    Avatar_Name = 'No file chosen';
  }

  async function handleSubmit() {
    resetMessages();

    if (!validate()) {
      return;
    }

    isSubmitting = true;

    const formData = new FormData();
    formData.append('first_name', First_Name.trim());
    formData.append('last_name', Last_Name.trim());
    formData.append('date_of_birth', Date_of_Birth);
    formData.append('email', email.trim().toLowerCase());
    formData.append('password', password);
    formData.append('nickname', Nickname.trim());
    formData.append('about_me', About_Me.trim());

    if (avatarFile) {
      formData.append('avatar', avatarFile);
    }

    try {
      const response = await fetch('http://localhost:8080/api/register', {
        method: 'POST',
        body: formData,
        credentials: 'include',
      });

      const data = await response.json().catch(() => ({}));

      if (!response.ok) {
        errors = {
          ...errors,
          ...(data.errors ?? {}),
        };
        submitError = data.message ?? 'register failed';
        return;
      }

      submitMessage = data.message ?? 'Account created successfully';
      First_Name = '';
      Last_Name = '';
      Date_of_Birth = '';
      Avatar_Name = 'No file chosen';
      Nickname = '';
      About_Me = '';
      email = '';
      password = '';
      avatarFile = null;
      errors = {
        first_name: '',
        last_name: '',
        date_of_birth: '',
        email: '',
        password: '',
        nickname: '',
        about_me: '',
      };
      setTimeout(() => {
        goto(`./`);
      }, 1500);
    } catch (error) {
      submitError = 'Unable to reach the server. Please try again.';
    } finally {
      isSubmitting = false;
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
    <h1>Create Account</h1>
    <h2>Join our social network today</h2>
    <form on:submit|preventDefault={handleSubmit}>
      <div>
        <label for="first-name">First Name *</label>
        <input id="first-name" type="text" maxlength="20" placeholder="First Name" bind:value={First_Name} />
        {#if errors.first_name}
          <small style="color:red">{errors.first_name}</small>
        {/if}
      </div>
      <div>
        <label for="last-name">Last Name *</label>
        <input id="last-name" type="text" maxlength="20" placeholder="Last Name" bind:value={Last_Name} />
        {#if errors.last_name}
          <small style="color:red">{errors.last_name}</small>
        {/if}
      </div>
      <div>
        <label for="email">Email *</label>
        <input id="email" type="email" maxlength="50" placeholder="Email" bind:value={email} />
        {#if errors.email}
          <small style="color:red">{errors.email}</small>
        {/if}
      </div>
      <div>
        <label for="password">Password *</label>
        <input id="password" type="password" placeholder="Password" bind:value={password} />
        {#if errors.password}
          <small style="color:red">{errors.password}</small>
        {/if}
      </div>
      <div>
        <label for="date-of-birth">Date of Birth *</label>
        <input id="date-of-birth" type="date" placeholder="Date of Birth" bind:value={Date_of_Birth} />
        {#if errors.date_of_birth}
          <small style="color:red">{errors.date_of_birth}</small>
        {/if}
      </div>
      <div>
        <label for="nickname">Nickname</label>
        <input id="nickname" maxlength="15" type="text" placeholder="Nickname" bind:value={Nickname} />
        {#if errors.nickname}
          <small style="color:red">{errors.nickname}</small>
        {/if}
      </div>

      <div>
        <label for="avatar">Avatar Image</label>
        <div class="file-box">
          <label class="custom-file">
            Choose Image
            <input id="avatar" type="file" accept="image/*" on:change={handleAvatarChange} />
          </label>
          <span class="file-name">{Avatar_Name}</span>
        </div>
      </div>

      <div>
        <label for="about-me">About Me</label>
        <textarea id="about-me" maxlength="200" placeholder="About Me" bind:value={About_Me}></textarea>
        {#if errors.about_me}
          <small style="color:red">{errors.about_me}</small>
        {/if}
      </div>

      {#if submitError}
        <p class="status error">{submitError}</p>
      {/if}

      {#if submitMessage}
        <p class="status success">{submitMessage}</p>
      {/if}

      <button type="submit" disabled={isSubmitting}>
        {#if isSubmitting}
          Creating Account...
        {:else}
          Create Account
        {/if}
      </button>
    </form>
    <p>Already have an account? <a href="./">Log In</a></p>
  </div>
</main>

<style>
  * {
    box-sizing: border-box;
    margin: 0;
    padding: 0;
    font-family:
      system-ui,
      -apple-system,
      sans-serif;
  }

  main {
    min-height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
    background: linear-gradient(to bottom right, #f5f7ff, #e9edff, #f3f4f6);
    padding: 20px;
  }

  #container {
    width: 100%;
    max-width: 520px;
    background: rgba(255, 255, 255, 0.95);
    padding: 32px;
    border-radius: 16px;
    box-shadow: 0 10px 25px rgba(0, 0, 0, 0.08);
    text-align: center;
  }

  #container > div:first-child {
    width: 64px;
    height: 64px;
    margin: 0 auto 16px;
    border-radius: 999px;
    background: #dbeafe;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  svg {
    color: #2563eb;
  }

  h1 {
    font-size: 28px;
    font-weight: 700;
    color: #111827;
  }

  h2 {
    margin-top: 8px;
    margin-bottom: 28px;
    font-size: 15px;
    color: #6b7280;
    font-weight: 400;
  }

  form {
    text-align: left;
  }

  form > div {
    margin-bottom: 16px;
  }

  label {
    display: block;
    margin-bottom: 8px;
    font-size: 14px;
    color: #111827;
    font-weight: 600;
  }

  input,
  textarea {
    width: 100%;
    padding: 12px;
    border-radius: 10px;
    border: 1px solid #d1d5db;
    font-size: 14px;
    background: #f9fafb;
  }

  input:focus,
  textarea:focus {
    outline: none;
    border-color: #2563eb;
    background: #fff;
    box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.15);
  }

  textarea {
    min-height: 110px;
    resize: vertical;
  }

  .file-box {
    display: flex;
    align-items: center;
    gap: 12px;
    flex-wrap: wrap;
  }

  .custom-file {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 10px 14px;
    border-radius: 10px;
    background: #e5edff;
    color: #1d4ed8;
    cursor: pointer;
  }

  .custom-file input {
    display: none;
  }

  .file-name {
    color: #4b5563;
    font-size: 14px;
  }

  .status {
    margin-bottom: 16px;
    padding: 10px 12px;
    border-radius: 10px;
    font-size: 14px;
  }

  .status.error {
    background: #fef2f2;
    color: #b91c1c;
  }

  .status.success {
    background: #ecfdf5;
    color: #047857;
  }

  button {
    width: 100%;
    padding: 14px;
    border: none;
    border-radius: 10px;
    background: #111827;
    color: white;
    font-size: 15px;
    font-weight: 600;
    cursor: pointer;
  }

  button:disabled {
    cursor: wait;
    opacity: 0.75;
  }

  p {
    margin-top: 20px;
    color: #6b7280;
    font-size: 14px;
  }

  a {
    color: #2563eb;
    text-decoration: none;
    font-weight: 600;
  }

  a:hover {
    text-decoration: underline;
  }
</style>
