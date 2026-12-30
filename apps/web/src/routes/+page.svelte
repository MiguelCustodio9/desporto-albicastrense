<script>
  export let data;
  const municipalities = [
    'Castelo Branco', 'Covilhã', 'Fundão', 'Belmonte', 'Penamacor',
    'Idanha-a-Nova', 'Oleiros', 'Proença-a-Nova', 'Sertã', 'Vila de Rei',
    'Vila Velha de Ródão'
  ];
  const sections = [
    { number: '01', title: 'Resultados', description: 'Acompanha jogos, calendários e classificações.' },
    { number: '02', title: 'Clubes', description: 'Explora os clubes e as equipas do distrito.' },
    { number: '03', title: 'Atletas', description: 'Consulta perfis, percursos e estatísticas.' },
    { number: '04', title: 'Competições', description: 'Segue provas distritais e nacionais.' }
  ];
</script>

<svelte:head>
  <title>Desporto Albicastrense — O desporto do nosso distrito</title>
  <meta name="description" content="O ponto de encontro do futebol e futsal no distrito de Castelo Branco." />
</svelte:head>

<div class="site-shell">
  <header class="topbar">
    <a class="brand" href="/" aria-label="Desporto Albicastrense - início">
      <span class="brand-mark">DA</span>
      <span>DESPORTO <b>ALBICASTRENSE</b></span>
    </a>
    <nav aria-label="Navegação principal">
      <a href="#cobertura">Cobertura</a>
      <a href="#explorar">Explorar</a>
      <a class="nav-cta" href="#sobre">O projeto <span>↗</span></a>
    </nav>
  </header>

  <main>
    <section class="hero">
      <div class="hero-copy">
        <p class="eyebrow"><span class="live-dot"></span> FUTEBOL · FUTSAL · CASTELO BRANCO</p>
        <h1>O desporto do<br /><em>nosso distrito.</em></h1>
        <p class="hero-description">Clubes, atletas, resultados e histórias. Um ponto de encontro para acompanhar o futebol e o futsal de todo o distrito de Castelo Branco.</p>
        <div class="hero-actions">
          <a class="button-primary" href="#explorar">Explorar o portal <span>↗</span></a>
          <a class="button-text" href="#cobertura">Conhecer a cobertura <span>↓</span></a>
        </div>
      </div>
      <div class="hero-panel" aria-label="Modalidades abrangidas">
        <div class="panel-top"><span>MAPA DESPORTIVO</span><span>PT · CB</span></div>
        <div class="panel-emblem">DA<span>✳</span></div>
        <div class="panel-rule"></div>
        <div class="panel-bottom"><strong>11</strong><span>CONCELHOS<br />ABRANGIDOS</span></div>
        <div class="panel-watermark">CB</div>
      </div>
      <div class="hero-index"><span>01 / 04</span><span>INFORMAÇÃO · COMUNIDADE · IDENTIDADE</span></div>
    </section>

    <section class="intro-strip" id="sobre">
      <span class="strip-label">A NOSSA MISSÃO</span>
      <p>Dar visibilidade a quem faz o desporto acontecer — <strong>em cada clube, em cada escalão, em cada concelho.</strong></p>
    </section>

    <section class="explore-section" id="explorar">
      <div class="section-heading">
        <div><p class="eyebrow">DESCOBRE O DISTRITO</p><h2>Tudo começa <em>aqui.</em></h2></div>
        <span class="section-count">01 — 04</span>
      </div>
      <div class="feature-grid">
        {#each sections as section}
          <a class="feature-card" href="#cobertura">
            <span class="feature-number">{section.number}</span>
            <div><h3>{section.title}</h3><p>{section.description}</p></div>
            <span class="feature-arrow">↗</span>
          </a>
        {/each}
      </div>
    </section>

    <section class="coverage-section" id="cobertura">
      <div class="coverage-copy"><p class="eyebrow">11 CONCELHOS · UM DISTRITO</p><h2>Da serra à<br /><em>planície.</em></h2><p>Uma cobertura que atravessa o território, sem deixar nenhum clube para trás. Futebol e futsal, masculino e feminino, formação e seniores.</p></div>
      <div class="municipality-list">
        {#each municipalities as municipality, i}
          <div class="municipality"><span>{String(i + 1).padStart(2, '0')}</span><strong>{municipality}</strong><span>↗</span></div>
        {/each}
      </div>
    </section>

    <section class="status-section">
      <div><span class="status-pulse"></span><span>ESTADO DO PROJETO</span></div>
      <strong>Estamos a construir a casa do desporto albicastrense.</strong>
      <span class:ok={data.apiStatus === 'operacional'} class="api-status">API {data.apiStatus}</span>
    </section>
  </main>

  <footer><a class="brand" href="/"><span class="brand-mark">DA</span><span>DESPORTO <b>ALBICASTRENSE</b></span></a><span>CASTELO BRANCO · PORTUGAL</span><span>© 2026 DESPORTO ALBICASTRENSE</span></footer>
</div>
