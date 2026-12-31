<script>
  let { data } = $props();
  let email = $state('');
  let password = $state('');
  let loading = $state(false);
  let error = $state('');

  /** @param {SubmitEvent} event */
  async function submit(event) {
    event.preventDefault();
    error = '';
    loading = true;
    try {
      const response = await fetch(`${data.apiBase}/api/v1/auth/login`, {
        method: 'POST', credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password })
      });
      const result = await response.json();
      if (!response.ok) throw new Error(result.error ?? 'Não foi possível iniciar sessão.');
      const next = new URLSearchParams(window.location.search).get('next');
      window.location.assign(next?.startsWith('/') && !next.startsWith('//') ? next : '/sugestoes');
    } catch (err) {
      error = err instanceof Error ? err.message : 'Não foi possível contactar o servidor.';
    } finally { loading = false; }
  }
</script>
<svelte:head><title>Iniciar sessão — Desporto Albicastrense</title></svelte:head>
<main class="account-page">
  <a class="account-brand" href="/">DA<span>.</span> <small>DESPORTO ALBICASTRENSE</small></a>
  <section class="account-card">
    <div class="account-kicker">COMUNIDADE · 02 / ACESSO</div>
    <h1>Entra<br />no <em>jogo.</em></h1>
    <p class="account-intro">Inicia sessão para acompanhares as tuas sugestões e contribuíres para o arquivo desportivo do distrito.</p>
    <form onsubmit={submit}>
      <label>Email<input bind:value={email} type="email" autocomplete="email" required placeholder="nome@email.com" /></label>
      <label>Palavra-passe<input bind:value={password} type="password" autocomplete="current-password" required placeholder="A tua palavra-passe" /></label>
      {#if error}<p class="account-message error" role="alert">{error}</p>{/if}
      <button class="account-submit" type="submit" disabled={loading}>{loading ? 'A validar…' : 'Iniciar sessão'} <span>↗</span></button>
    </form>
    <p class="account-switch">Ainda não tens conta? <a href="/registo">Regista-te ↗</a></p>
  </section>
  <footer class="account-footer"><a href="/">← Voltar ao portal</a><span>CASTELO BRANCO · PORTUGAL</span></footer>
</main>
