<script>
  import { onMount } from 'svelte';
  let { data } = $props();
  let status = $state('A confirmar o teu endereço de email…');
  let error = $state(false);

  onMount(() => {
    void (async () => {
      const token = new URLSearchParams(window.location.search).get('token');
      if (!token) {
        status = 'O link de confirmação não é válido.';
        error = true;
        return;
      }
      try {
        const response = await fetch(`${data.apiBase}/api/v1/auth/verify-email`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ token })
        });
        const result = await response.json();
        if (!response.ok) throw new Error(result.error ?? 'Não foi possível confirmar o email.');
        status = result.message;
      } catch (err) {
        status = err.message ?? 'Não foi possível contactar o servidor.';
        error = true;
      }
    })();
  });
</script>

<svelte:head><title>Verificação de email — Desporto Albicastrense</title></svelte:head>
<main class="account-page">
  <a class="account-brand" href="/">DA<span>.</span> <small>DESPORTO ALBICASTRENSE</small></a>
  <section class="account-card verify-card">
    <div class="account-kicker">COMUNIDADE · 03 / CONFIRMAÇÃO</div>
    <h1>Email<br /><em>verificado.</em></h1>
    <p class="account-intro" class:account-error-text={error} role="status">{status}</p>
    <a class="account-submit account-link-button" href="/entrar">Continuar <span>↗</span></a>
  </section>
  <footer class="account-footer"><a href="/">← Voltar ao portal</a><span>CASTELO BRANCO · PORTUGAL</span></footer>
</main>
