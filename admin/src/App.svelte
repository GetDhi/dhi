<script lang="ts">
  const checks = [
    "Embedded admin assets are available today",
    "The Svelte app scaffold is ready for dependency install",
    "Authentication and dashboard work begins in Phase 1",
  ];
</script>

<svelte:head>
  <title>Dhi Admin</title>
</svelte:head>

<main>
  <section class="card">
    <p class="eyebrow">Phase 0</p>
    <h1>Dhi Admin</h1>
    <p class="lede">
      The frontend scaffold is intentionally small right now. We are keeping the app runnable while leaving a clean path for the real admin experience.
    </p>

    <ul>
      {#each checks as check}
        <li>{check}</li>
      {/each}
    </ul>
  </section>
</main>

<style>
  :global(body) {
    margin: 0;
    min-height: 100vh;
    font-family: Georgia, serif;
    color: #1e2a2f;
    background: linear-gradient(135deg, #f7f0e7 0%, #e9f1ed 100%);
  }

  main {
    display: grid;
    min-height: 100vh;
    place-items: center;
    padding: 1.5rem;
  }

  .card {
    width: min(42rem, 100%);
    border: 1px solid rgba(30, 42, 47, 0.12);
    border-radius: 1.25rem;
    background: rgba(255, 255, 255, 0.9);
    padding: 2rem;
    box-shadow: 0 18px 40px rgba(30, 42, 47, 0.08);
  }

  .eyebrow {
    margin: 0 0 0.75rem;
    color: #0f766e;
    font-size: 0.85rem;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  h1 {
    margin: 0 0 1rem;
    font-size: clamp(2rem, 6vw, 4rem);
    line-height: 0.95;
  }

  .lede,
  li {
    color: #53616a;
    line-height: 1.7;
  }
</style>
