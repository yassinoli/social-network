<script>
  import { incrementer } from '$lib/js/js.js';
  import logo from '$lib/assets/favicon.svg';
  let count = 0;
</script>

<main>
  <img src={logo} alt="Mon logo" width="200" height="200" />
  <!-- Avec import -->
  <h1>Ma deuxieme page Svelte !</h1>

  <button
    on:click={() => {
      count = incrementer();
    }}
  >
    Compteur: {count}
  </button>
  <a href="/">retoure a la page pricipale ce moment</a>
</main>

<style src="$lib/css/style.css"></style>
