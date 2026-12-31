<script>
  import { onMount } from 'svelte';
  let { data } = $props();
  let user=$state(null),items=$state([]),loading=$state(true),error=$state(''),filter=$state('pending'),notes=$state({});
  const labels={club:'Clube',team:'Equipa',player:'Atleta',staff:'Treinador / Staff',competition:'Competição',match:'Jogo / Resultado',news:'Notícia',photo:'Fotografia'};
  async function request(path,options={}) {
    const response=await fetch(`${data.apiBase}/api/v1${path}`,{...options,credentials:'include',headers:{...(options.headers??{}),...(options.body?{'Content-Type':'application/json'}:{})}});
    const result=await response.json();if(!response.ok)throw new Error(result.error??'Ocorreu um erro.');return result;
  }
  async function refresh() {
    loading=true;error='';
    try { const account=await request('/auth/me');if(account.user.role!=='admin'){window.location.replace('/');return;}user=account.user;const result=await request(`/admin/submissions?status=${filter}`);items=result.data; }
    catch(err) { if(!user)window.location.replace('/entrar?next=%2Fadmin%2Fsugestoes');else error=err.message; }
    finally {loading=false;}
  }
  async function decide(item,status) {
    error='';
    try {await request(`/admin/submissions/${item.id}`,{method:'PATCH',body:JSON.stringify({status,note:notes[item.id]??''})});await refresh();}
    catch(err){error=err.message;}
  }
  async function logout(){await request('/auth/logout',{method:'POST'});window.location.assign('/');}
  onMount(() => { void (async () => { try { const account=await request('/auth/me'); user=account.user; if(account.user.role!=='admin') window.location.replace('/'); else await refresh(); } catch { window.location.replace('/entrar?next=%2Fadmin%2Fsugestoes'); } })(); });
</script>
<svelte:head><title>Administração de sugestões — Desporto Albicastrense</title></svelte:head>
<main class="account-page dashboard-page">
  <header class="account-dashboard-head"><a class="account-brand" href="/">DA<span>.</span> <small>ADMINISTRAÇÃO</small></a><nav><a href="/">Portal ↗</a><button onclick={logout}>Terminar sessão</button></nav></header>
  <section class="account-dashboard"><div class="account-kicker">BACK OFFICE · MODERAÇÃO</div><h1>Fila de<br /><em>validação.</em></h1>
    <div class="admin-filter"><label>Estado das sugestões<select bind:value={filter} onchange={refresh}><option value="pending">Pendentes</option><option value="approved">Aprovadas</option><option value="rejected">Rejeitadas</option><option value="">Todas</option></select></label><span>{items.length} registos</span></div>
    {#if error}<p class="account-message error">{error}</p>{/if}
    {#if loading}<p class="account-intro">A carregar sugestões…</p>{:else if items.length===0}<p class="empty-history">Não existem sugestões neste filtro.</p>{:else}
      <div class="admin-submission-list">{#each items as item}
        <article class="admin-submission"><div class="admin-submission-meta"><span>{labels[item.content_type]??item.content_type} · {new Date(item.submitted_at).toLocaleString('pt-PT')}</span><span>{item.status}</span></div>
          <h2>{item.summary}</h2><p>{item.description}</p><small>Enviado por {item.user_name} · {item.user_email}</small>
          {#if item.source_url}<a class="source-link" href={item.source_url} target="_blank" rel="noreferrer">Abrir fonte ↗</a>{/if}
          <details><summary>Dados adicionais</summary><pre>{JSON.stringify(item.payload,null,2)}</pre></details>
          {#if item.status==='pending'}<label>Nota para o utilizador<textarea rows="2" bind:value={notes[item.id]} placeholder="Opcional — explica a decisão" /></label><div class="admin-actions"><button class="approve-button" onclick={()=>decide(item,'approved')}>Aprovar</button><button class="reject-button" onclick={()=>decide(item,'rejected')}>Rejeitar</button></div>{/if}
        </article>
      {/each}</div>
    {/if}
  </section>
  <footer class="account-footer"><a href="/">← Voltar ao portal</a><span>ACESSO RESTRITO · {user?.display_name??'ADMIN'}</span></footer>
</main>
