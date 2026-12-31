<script>
  let { data } = $props();
  let displayName = $state('');
  let email = $state('');
  let password = $state('');
  let confirmation = $state('');
  let loading = $state(false);
  let message = $state('');
  let error = $state('');

  /** @param {SubmitEvent} event */
  async function submit(event) {
    event.preventDefault();
    message = '';
    error = '';
    if (password !== confirmation) { error = 'As palavras-passe não coincidem.'; return; }
    loading = true;
    try {
      const response = await fetch(`${data.apiBase}/api/v1/auth/register`, {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ display_name: displayName, email, password })
      });
      const result = await response.json();
      if (!response.ok) throw new Error(result.error ?? 'Não foi possível criar a conta.');
      message = result.message;
      password = '';
      confirmation = '';
    } catch (err) {
      error = err instanceof Error ? err.message : 'Não foi possível contactar o servidor.';
    } finally { loading = false; }
  }
</script>
<svelte:head><title>Criar conta — Desporto Albicastrense</title><meta name="description" content="Cria uma conta para enviares sugestões ao Desporto Albicastrense." /></svelte:head>
<main class="account-page">
  <a class="account-brand" href="/">DA<span>.</span> <small>DESPORTO ALBICASTRENSE</small></a>
  <section class="account-card">
    <div class="account-kicker">COMUNIDADE · 01 / REGISTO</div>
    <h1>Faz parte<br />do <em>jogo.</em></h1>
    <p class="account-intro">Cria uma conta para sugerires correções, acrescentares informação e ajudares a manter o desporto do distrito atualizado.</p>
    {#if message}
      <div class="account-message success" role="status">{message}</div>
      <p class="account-help">Enviámos um link de confirmação para o endereço indicado. Confirma o email antes de iniciares sessão.</p>
    {:else}
      <form onsubmit={submit}>
        <label>Nome<input bind:value={displayName} autocomplete="name" minlength="2" maxlength="80" required placeholder="O teu nome" /></label>
        <label>Email<input bind:value={email} type="email" autocomplete="email" maxlength="254" required placeholder="nome@email.com" /></label>
        <label>Palavra-passe<input bind:value={password} type="password" autocomplete="new-password" minlength="10" maxlength="128" required placeholder="Mínimo de 10 caracteres" /></label>
        <label>Confirmar palavra-passe<input bind:value={confirmation} type="password" autocomplete="new-password" minlength="10" maxlength="128" required placeholder="Repete a palavra-passe" /></label>
        {#if error}<p class="account-message error" role="alert">{error}</p>{/if}
        <button class="account-submit" type="submit" disabled={loading}>{loading ? 'A criar conta…' : 'Criar conta'} <span>↗</span></button>
      </form>
    {/if}
    <p class="account-switch">Já tens conta? <a href="/entrar">Inicia sessão ↗</a></p>
  </section>
  <footer class="account-footer"><a href="/">← Voltar ao portal</a><span>CASTELO BRANCO · PORTUGAL</span></footer>
</main>
