<script>
  import { onMount } from 'svelte';
  let { data } = $props();
  /** @type {{id:string,email:string,display_name:string,role:string}|null} */
  let user = $state(null);
  /** @type {Array<{id:string,content_type:string,summary:string,status:string,submitted_at:string,review_note?:string|null}>} */
  let items = $state([]);
  let loading = $state(true);
  let sending = $state(false);
  let message = $state('');
  let error = $state('');
  let form = $state({ content_type:'club', summary:'', description:'', source_url:'' });
  /** @type {Record<string,string>} */
  const labels = { club:'Clube', team:'Equipa', player:'Atleta', staff:'Treinador / Staff', competition:'Competição', match:'Jogo / Resultado', news:'Notícia', photo:'Fotografia' };
  /** @type {Record<string,string>} */
  const statusLabels = { pending:'Em análise', approved:'Aprovada', rejected:'Rejeitada', withdrawn:'Retirada' };

  /** @param {string} path @param {RequestInit} [options] */
  async function request(path, options = {}) {
    const response = await fetch(`${data.apiBase}/api/v1${path}`, {
      ...options, credentials:'include',
      headers:{ ...(options.headers ?? {}), ...(options.body ? {'Content-Type':'application/json'} : {}) }
    });
    const result = await response.json();
    if (!response.ok) throw new Error(result.error ?? 'Ocorreu um erro.');
    return result;
  }

  async function refresh() {
    try {
      const [account, submissions] = await Promise.all([request('/auth/me'), request('/submissions/mine')]);
      user = account.user;
      items = submissions.data;
    } catch {
      window.location.replace('/entrar?next=%2Fsugestoes');
    } finally { loading = false; }
  }

  /** @param {SubmitEvent} event */
  async function submit(event) {
    event.preventDefault();
    sending = true; message = ''; error = '';
    try {
      const result = await request('/submissions', { method:'POST', body:JSON.stringify({...form,payload:{}}) });
      message = result.message;
      form = { content_type:'club', summary:'', description:'', source_url:'' };
      await refresh();
    } catch (err) {
      error = err instanceof Error ? err.message : 'Não foi possível enviar a sugestão.';
    } finally { sending = false; }
  }

  async function logout() {
    await request('/auth/logout', {method:'POST'});
    window.location.assign('/');
  }
  onMount(() => { void refresh(); });
</script>
<svelte:head><title>As minhas sugestões — Desporto Albicastrense</title></svelte:head>
<main class="account-page dashboard-page">
  <header class="account-dashboard-head">
    <a class="account-brand" href="/">DA<span>.</span> <small>DESPORTO ALBICASTRENSE</small></a>
    <nav><a href="/">Portal ↗</a><button onclick={logout}>Terminar sessão</button></nav>
  </header>
  {#if loading}
    <section class="account-dashboard"><p class="account-intro">A carregar a tua área…</p></section>
  {:else}
    <section class="account-dashboard">
      <div class="account-kicker">ÁREA DA COMUNIDADE · {user?.display_name?.toUpperCase()}</div>
      <h1>As tuas<br /><em>sugestões.</em></h1>
      <div class="suggestion-grid">
        <section class="suggestion-form">
          <h2>Contribuir para o distrito.</h2>
          <p>Envia uma correção ou informação nova. A equipa editorial irá validar a sugestão antes de a publicar.</p>
          <form onsubmit={submit}>
            <label>Tipo de informação
              <select bind:value={form.content_type}>
                {#each Object.entries(labels) as [value,label]}<option {value}>{label}</option>{/each}
              </select>
            </label>
            <label>Resumo<input bind:value={form.summary} minlength="5" maxlength="180" required placeholder="Ex.: Atualização do pavilhão do clube" /></label>
            <label>Descrição<textarea bind:value={form.description} minlength="10" maxlength="5000" rows="5" required placeholder="Explica o que deve ser corrigido ou acrescentado…"></textarea></label>
            <label>Fonte / comprovativo (opcional)<input bind:value={form.source_url} type="url" placeholder="https://" /></label>
            {#if message}<p class="account-message success" role="status">{message}</p>{/if}
            {#if error}<p class="account-message error" role="alert">{error}</p>{/if}
            <button class="account-submit" disabled={sending}>{sending ? 'A enviar…' : 'Enviar para validação'} <span>↗</span></button>
          </form>
        </section>
        <section class="suggestion-history">
          <h2>O teu histórico <span>{items.length}</span></h2>
          {#if items.length}
            {#each items as item}
              <article class="suggestion-entry">
                <div><small>{labels[item.content_type] ?? item.content_type} · {new Date(item.submitted_at).toLocaleDateString('pt-PT')}</small><b class={item.status === 'approved' ? 'status-approved' : item.status === 'rejected' ? 'status-rejected' : ''}>{statusLabels[item.status] ?? item.status}</b></div>
                <h3>{item.summary}</h3>
                {#if item.review_note}<p>{item.review_note}</p>{/if}
              </article>
            {/each}
          {:else}
            <p class="empty-history">Ainda não enviaste sugestões. A primeira pode começar aqui.</p>
          {/if}
        </section>
      </div>
    </section>
  {/if}
  <footer class="account-footer"><a href="/">← Voltar ao portal</a><span>INFORMAÇÃO VALIDADA ANTES DE PUBLICAR</span></footer>
</main>
