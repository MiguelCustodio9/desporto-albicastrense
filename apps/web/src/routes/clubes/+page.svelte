<script>
  let { data } = $props();

  const pageSize = 20;
  const pageNumber = $derived(Math.floor(data.offset / pageSize) + 1);
  const totalPages = $derived(data.pagination ? Math.max(1, Math.ceil(data.pagination.total / pageSize)) : 1);

  /** @type {(offset: number) => string} */
  const pageHref = (offset) => {
    const params = new URLSearchParams();
    if (data.q) params.set('q', data.q);
    if (data.municipality) params.set('municipality', data.municipality);
    if (offset > 0) params.set('offset', String(offset));
    const query = params.toString();
    return query ? `/clubes?${query}` : '/clubes';
  };

  /** @type {(name: string) => string} */
  const initials = (name) => {
    return name.split(/\s+/).slice(0, 2).map((part) => part[0]).join('').toUpperCase();
  };
</script>

<svelte:head>
  <title>Clubes — Desporto Albicastrense</title>
  <meta name="description" content="Descobre os clubes de futebol e futsal do distrito de Castelo Branco." />
</svelte:head>

<div class="clubs-page">
  <header class="clubs-header">
    <a class="clubs-brand" href="/">DA<span>.</span> <small>DESPORTO ALBICASTRENSE</small></a>
    <nav aria-label="Navegação principal">
      <a href="/">Início</a>
      <a class="active" href="/clubes">Clubes</a>
    </nav>
  </header>

  <main>
    <section class="clubs-intro">
      <div class="clubs-eyebrow"><span>02 / AS CORES DO DISTRITO</span><span>FUTEBOL + FUTSAL</span></div>
      <h1>Os clubes.<br /><em>A nossa gente.</em></h1>
      <p>As instituições que dão vida ao desporto albicastrense. Pesquisa, descobre e acompanha os clubes dos onze concelhos.</p>
      <div class="clubs-count">
        <strong>{data.pagination?.total ?? '—'}</strong>
        <span>{data.pagination ? 'CLUBES VALIDADOS' : 'A CONSULTAR CLUBES'}</span>
      </div>
    </section>

    <section class="clubs-directory" aria-label="Diretório de clubes">
      <form class="clubs-filters" method="GET" action="/clubes">
        <label class="club-search">
          <span>PESQUISAR CLUBE</span>
          <input type="search" name="q" value={data.q} placeholder="Nome do clube..." maxlength="100" />
        </label>
        <label class="club-municipality">
          <span>CONCELHO</span>
          <select name="municipality" value={data.municipality}>
            <option value="">Todos os concelhos</option>
            {#each data.municipalities as item (item.id)}
              <option value={item.slug}>{item.name}</option>
            {/each}
          </select>
        </label>
        <button type="submit">PESQUISAR <span>↗</span></button>
        {#if data.q || data.municipality}
          <a class="clear-filters" href="/clubes">LIMPAR</a>
        {/if}
      </form>

      {#if !data.apiAvailable}
        <div class="clubs-empty">
          <span class="empty-symbol">!</span>
          <span class="empty-label">LIGAÇÃO INDISPONÍVEL</span>
          <h2>Não foi possível<br /><em>carregar os clubes.</em></h2>
          <p>Confirma se a API e a base de dados estão ligadas e tenta novamente.</p>
          <a href="/clubes">TENTAR NOVAMENTE ↗</a>
        </div>
      {:else if data.clubs.length === 0}
        <div class="clubs-empty">
          <span class="empty-symbol">✳</span>
          <span class="empty-label">{data.q || data.municipality ? 'SEM RESULTADOS' : 'DIRETÓRIO EM CONSTRUÇÃO'}</span>
          <h2>{data.q || data.municipality ? 'Não encontrámos<br /><em>esse clube.</em>' : 'As próximas<br /><em>cores estão a chegar.</em>'}</h2>
          <p>{data.q || data.municipality ? 'Experimenta alterar a pesquisa ou escolher outro concelho.' : 'Ainda não existem clubes validados na plataforma. Estamos a preparar o diretório para representar todos os clubes do distrito.'}</p>
          {#if data.q || data.municipality}
            <a href="/clubes">VER TODOS OS CLUBES ↗</a>
          {/if}
        </div>
      {:else}
        <div class="clubs-results-head">
          <span>{data.pagination.total} CLUBES ENCONTRADOS</span>
          <span>PÁGINA {pageNumber} / {totalPages}</span>
        </div>
        <div class="clubs-grid">
          {#each data.clubs as club (club.id)}
            <article class="club-card">
              <div class="club-card-top"><span>CLUBE / {club.municipality?.name ?? 'DISTRITO'}</span><b>↗</b></div>
              <div class="club-identity">
                {#if club.crest_url}
                  <img class="club-crest" src={club.crest_url} alt={'Emblema do ' + club.name} loading="lazy" />
                {:else}
                  <div class="club-crest-placeholder" aria-hidden="true">{initials(club.name)}</div>
                {/if}
                <div><h2>{club.name}</h2><p>{club.municipality?.name ?? 'Distrito de Castelo Branco'}</p></div>
              </div>
              <div class="club-card-bottom">
                <span>{club.founded_year ? 'FUNDADO EM ' + club.founded_year : 'DESPORTO ALBICASTRENSE'}</span>
                {#if club.website_url}
                  <a href={club.website_url} target="_blank" rel="noreferrer">WEBSITE ↗</a>
                {:else}
                  <span>PERFIL EM BREVE</span>
                {/if}
              </div>
            </article>
          {/each}
        </div>
        {#if totalPages > 1}
          <nav class="clubs-pagination" aria-label="Paginação">
            {#if data.offset > 0}
              <a href={pageHref(Math.max(0, data.offset - pageSize))}>← ANTERIOR</a>
            {:else}<span></span>{/if}
            <span>{pageNumber} / {totalPages}</span>
            {#if data.offset + pageSize < data.pagination.total}
              <a href={pageHref(data.offset + pageSize)}>SEGUINTE →</a>
            {:else}<span></span>{/if}
          </nav>
        {/if}
      {/if}
    </section>
  </main>

  <footer class="clubs-footer">
    <a href="/">DESPORTO ALBICASTRENSE<span>.</span></a>
    <span>FEITO NO DISTRITO. PARA O DISTRITO.</span>
  </footer>
</div>

<style>
  .clubs-page{max-width:1800px;margin:0 auto;padding:0 5.2%;min-height:100vh;background:var(--paper);color:var(--ink)}
  .clubs-header{height:92px;border-bottom:2px solid var(--ink);display:flex;align-items:center;justify-content:space-between}
  .clubs-brand{font:800 21px var(--display);letter-spacing:-.08em}.clubs-brand>span,.clubs-footer a span{color:var(--red)}.clubs-brand small{display:block;font:8px var(--mono);letter-spacing:.1em;margin-top:3px}
  .clubs-header nav{display:flex;gap:28px;font-size:12px;font-weight:700}.clubs-header nav a{padding:10px 0}.clubs-header nav a.active{color:var(--red);border-bottom:2px solid var(--red)}
  .clubs-intro{position:relative;padding:70px 0 62px;border-bottom:1px solid var(--line)}
  .clubs-eyebrow,.clubs-count span,.clubs-filters label>span,.clubs-filters button,.clubs-results-head,.club-card-top,.club-card-bottom,.clubs-pagination,.empty-label,.clubs-empty>a,.clubs-footer>span{font:9px var(--mono);letter-spacing:.1em}
  .clubs-eyebrow{display:flex;justify-content:space-between;color:var(--red)}
  .clubs-intro h1{font:800 clamp(66px,10vw,138px)/.86 var(--display);letter-spacing:-.1em;margin:40px 0 24px}
  .clubs-intro h1 em,.clubs-empty h2 em{font-style:normal;color:var(--red)}
  .clubs-intro>p{max-width:430px;font-size:14px;line-height:1.8;color:#62635b;margin:0}
  .clubs-count{position:absolute;right:2%;bottom:60px;display:flex;flex-direction:column;align-items:flex-end;gap:5px}
  .clubs-count strong{font:700 48px var(--display);letter-spacing:-.08em}.clubs-count span{color:#777}
  .clubs-directory{padding:34px 0 100px}
  .clubs-filters{display:grid;grid-template-columns:1.3fr 1fr auto auto;gap:12px;align-items:end;padding-bottom:30px;border-bottom:1px solid var(--line)}
  .clubs-filters label{display:flex;flex-direction:column;gap:9px}.clubs-filters label>span{color:#777}
  .clubs-filters input,.clubs-filters select{height:48px;width:100%;border:1px solid #bdb9ae;background:transparent;padding:0 14px;border-radius:0;color:var(--ink);font:13px 'DM Sans',sans-serif;min-width:0}
  .clubs-filters input:focus,.clubs-filters select:focus{outline:2px solid var(--red);outline-offset:2px}
  .clubs-filters button{height:48px;padding:0 20px;border:0;background:var(--red);color:white;cursor:pointer}
  .clubs-filters button span{font-size:15px;margin-left:12px}.clear-filters{font:9px var(--mono);padding:16px 4px;color:var(--red)}
  .clubs-empty{min-height:390px;display:flex;align-items:center;justify-content:center;flex-direction:column;text-align:center;padding:60px 20px}
  .empty-symbol{width:48px;height:48px;border:1px solid var(--red);border-radius:50%;display:grid;place-items:center;color:var(--red);font:24px var(--display);margin-bottom:20px}
  .empty-label{color:var(--red)}
  .clubs-empty h2{font:700 clamp(42px,6vw,72px)/.92 var(--display);letter-spacing:-.08em;margin:20px 0 14px}
  .clubs-empty p{max-width:420px;color:#686960;font-size:13px;line-height:1.8;margin:0}
  .clubs-empty>a{margin-top:24px;padding-bottom:7px;border-bottom:1px solid var(--red);color:var(--red)}
  .clubs-results-head{display:flex;justify-content:space-between;padding:20px 0;color:#777}
  .clubs-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px}
  .club-card{min-height:210px;padding:18px;background:#e8e4d9;border:1px solid #d5d0c4;display:flex;flex-direction:column;justify-content:space-between}
  .club-card-top,.club-card-bottom{display:flex;justify-content:space-between;gap:12px;color:#777;font-size:8px}
  .club-card-top b{font-size:17px;color:var(--red);font-weight:400}
  .club-identity{display:flex;align-items:center;gap:18px;padding:20px 0}
  .club-crest,.club-crest-placeholder{width:66px;height:66px;object-fit:contain;flex:0 0 66px}
  .club-crest-placeholder{display:grid;place-items:center;background:var(--ink);color:var(--paper);font:700 21px var(--display);letter-spacing:-.06em}
  .club-identity h2{font:700 25px/1.05 var(--display);letter-spacing:-.06em;margin:0 0 7px}
  .club-identity p{font-size:11px;color:#777;margin:0}
  .club-card-bottom{border-top:1px solid #c9c4b8;padding-top:13px;font-size:8px}
  .club-card-bottom a{color:var(--red)}
  .clubs-pagination{display:flex;justify-content:space-between;align-items:center;padding-top:28px;color:#777}
  .clubs-pagination a{color:var(--red);padding:10px 0}
  .clubs-footer{min-height:110px;border-top:1px solid var(--ink);display:flex;align-items:center;justify-content:space-between;gap:20px}
  .clubs-footer>a{font:800 15px var(--display);letter-spacing:-.04em}.clubs-footer>span{color:#777;font-size:8px}
  @media(max-width:700px){.clubs-page{padding:0 18px}.clubs-header{height:76px}.clubs-intro{padding:55px 0 40px}.clubs-intro h1{font-size:clamp(60px,13vw,90px);margin-top:32px}.clubs-count{position:static;align-items:flex-start;margin-top:30px}.clubs-count strong{font-size:38px}.clubs-filters{grid-template-columns:1fr 1fr}.club-search{grid-column:1/-1}.clubs-filters button{width:100%}.clear-filters{text-align:center}.clubs-grid{grid-template-columns:1fr}.club-card{min-height:195px}.clubs-directory{padding-bottom:65px}.clubs-footer{min-height:100px}.clubs-footer>span{max-width:130px;text-align:right;line-height:1.6}}
  @media(max-width:390px){.clubs-filters{grid-template-columns:1fr}.club-search{grid-column:auto}.clubs-filters button{width:100%}.clubs-eyebrow{font-size:7px}}
</style>
