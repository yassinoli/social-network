<script>
  import { page } from '$app/stores';
</script>

<div class="error-container">
  <h1>Error {$page.status}</h1>
  
  <p>{$page.error?.message}</p>
  
  <a href="/">Go back home</a>
</div>

<style>
  .error-container {
    font-family: Arial, sans-serif;
    padding: 2rem;
    text-align: center;
  }
  h1 {
    color: #ff3e00; /* Svelte Orange */
    font-size: 3rem;
  }
  p {
    font-size: 1.2rem;
    color: #666;
  }
</style>