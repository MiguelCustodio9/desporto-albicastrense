<script>
  let { data } = $props();
  let mobileMenuOpen = $state(false);

  const fallbackMunicipalities = [
    'Castelo Branco', 'Covilhã', 'Fundão', 'Belmonte', 'Penamacor',
    'Idanha-a-Nova', 'Oleiros', 'Proença-a-Nova', 'Sertã', 'Vila de Rei',
    'Vila Velha de Ródão'
  ];
  const municipalityNames = $derived(
    data.municipalities.length
      ? /** @type {Array<{name: string}>} */ (data.municipalities).map((municipality) => municipality.name)
      : fallbackMunicipalities
  );
  const modalityNames = $derived(
    data.modalities.length
      ? /** @type {Array<{name: string}>} */ (data.modalities).map((modality) => modality.name)
      : ['Futebol', 'Futsal']
  );

  const pillars = [
    { number: '01', title: 'Resultados', tag: 'EM CAMPO', description: 'Jogos, calendários e classificações de todas as competições.' },
    { number: '02', title: 'Clubes', tag: 'AS CORES', description: 'As instituições, as equipas e as pessoas que movem o distrito.' },
    { number: '03', title: 'Atletas', tag: 'QUEM JOGA', description: 'Percursos, plantéis e histórias de quem entra em campo.' },
    { number: '04', title: 'Competições', tag: 'EM DISPUTA', description: 'Do futebol de formação ao futsal sénior, sem fronteiras.' }
  ];
</script>

<svelte:head>
  <title>Desporto Albicastrense — O distrito joga aqui.</title>
  <meta name="description" content="Futebol e futsal em todo o distrito de Castelo Branco. Clubes, atletas, competições e resultados num só lugar." />
  <meta name="theme-color" content="#f1eee5" />
  <link rel="icon" type="image/svg+xml" href="/favicon.svg" />
</svelte:head>

<div class="page" id="top">
  <div class="topline">
    <span>PUBLICAÇÃO DESPORTIVA INDEPENDENTE</span>
    <span>CASTELO BRANCO, PORTUGAL <i></i> 2026/27</span>
  </div>

  <header class="masthead">
    <a class="wordmark" href="/" aria-label="Desporto Albicastrense — início">
      <span class="wordmark-symbol">D<span>A</span></span>
      <span class="wordmark-name">DESPORTO<br />ALBICASTRENSE<span class="wordmark-period">.</span></span>
    </a>
    <nav aria-label="Navegação principal">
      <a href="#universo">O universo</a>
      <a href="/clubes">Clubes</a>
      <a href="#territorio">Território</a>
      <a href="#projeto">Manifesto</a>
      <a href="/sugestoes">Contribuir</a>
      <a class="nav-index" href="/entrar">ENTRAR <span>↗</span></a>
    </nav>
    <button class="menu-button" aria-label="Abrir navegação" aria-expanded={mobileMenuOpen} onclick={() => (mobileMenuOpen = !mobileMenuOpen)}>{mobileMenuOpen ? "×" : "☰"}</button>
  </header>
  <nav class={mobileMenuOpen ? "mobile-nav open" : "mobile-nav"} aria-label="Navegação móvel">
    <a href="#universo" onclick={() => (mobileMenuOpen = false)}>O universo ↗</a>
    <a href="/clubes" onclick={() => (mobileMenuOpen = false)}>Clubes ↗</a>
    <a href="#territorio" onclick={() => (mobileMenuOpen = false)}>Território ↗</a>
    <a href="#projeto" onclick={() => (mobileMenuOpen = false)}>Manifesto ↗</a>
    <a href="/sugestoes" onclick={() => (mobileMenuOpen = false)}>Enviar sugestão ↗</a>
    <a href="/entrar" onclick={() => (mobileMenuOpen = false)}>Iniciar sessão ↗</a>
  </nav>

  <main>
    <section class="hero">
      <div class="hero-kicker"><span class="kicker-star">✳</span> O DESPORTO QUE ACONTECE PERTO DE TI</div>
      <div class="hero-title-wrap">
        <h1>O DISTRITO<br /><span>JOGA</span> <em>AQUI.</em></h1>
        <div class="hero-stamp" aria-label="Futebol e futsal">
          <span>{modalityNames[0]?.toUpperCase() ?? 'FUTEBOL'}</span><b>×</b><span>{modalityNames[1]?.toUpperCase() ?? 'FUTSAL'}</span>
          <div class="stamp-circle">DA<br />26—27</div>
        </div>
      </div>
      <div class="hero-bottom">
        <p>Do primeiro apito ao último minuto.<br />Todas as equipas. Todas as histórias.<br /><strong>Um distrito inteiro em jogo.</strong></p>
        <a class="round-link" href="#explorar" aria-label="Explorar o portal"><span>ENTRA<br />NO JOGO</span><b>↘</b></a>
        <div class="hero-art" aria-hidden="true">
          <div class="art-sun"></div><div class="art-pitch"><i></i><b></b><span></span></div>
          <div class="art-ball">✳</div>
          <span class="art-caption">40°16' N<br />07°29' W</span>
        </div>
      </div>
      <div class="hero-side-note">11 CONCELHOS<br />1 IDENTIDADE<br />∞ PAIXÃO</div>
      <div class="hero-serial">DA—001 / DISTRITO EM MOVIMENTO</div>
    </section>

    <section class="ticker" aria-label="Modalidades e cobertura">
      <div class="ticker-track">
        {#each Array(2) as _}
          <span>FUTEBOL</span><b>✳</b><span>FUTSAL</span><b>✳</b><span>FORMAÇÃO</span><b>✳</b><span>SENIORES</span><b>✳</b><span>MASCULINO</span><b>✳</b><span>FEMININO</span><b>✳</b>
        {/each}
      </div>
    </section>

    <section class="manifesto" id="projeto">
      <div class="section-label"><span>01 / MANIFESTO</span><span>MAIS DO QUE UM RESULTADO</span></div>
      <div class="manifesto-grid">
        <h2>Há um distrito<br />inteiro <em>para</em><br /><span>descobrir.</span></h2>
        <div class="manifesto-copy">
          <span class="big-asterisk">✳</span>
          <p>O talento não vive só nos grandes palcos. Vive nos pavilhões, nos campos, nas bancadas e nas aldeias. Queremos dar-lhe o lugar que merece.</p>
          <p>Um ponto de encontro para acompanhar o futebol e o futsal de Castelo Branco — com informação organizada, histórias locais e espaço para todos os clubes.</p>
          <a class="text-link" href="#territorio">CONHECE O NOSSO TERRITÓRIO <span>↘</span></a>
        </div>
      </div>
    </section>

    <section class="universe" id="universo">
      <div class="section-label light"><span>02 / O QUE ACONTECE</span><span>QUATRO FORMAS DE VIVER O JOGO</span></div>
      <div class="universe-heading"><h2>O jogo não<br /><em>fica por aqui.</em></h2><span>EXPLORA<br />O UNIVERSO DA</span></div>
      <div class="universe-cards" id="explorar">
        {#each pillars as pillar, i}
          <a class={i === 1 || i === 3 ? "universe-card orange" : "universe-card"} href={pillar.title === "Clubes" ? "/clubes" : "#territorio"}>
            <div class="card-top"><span>{pillar.number} / {pillar.tag}</span><b>↗</b></div>
            <div class="card-graphic" aria-hidden="true">
              {#if i === 0}<div class="graphic-score"><span>HOME</span><strong>— : —</strong><span>AWAY</span></div>
              {:else if i === 1}<div class="graphic-badge">CLUB<br />LOCAL</div>
              {:else if i === 2}<div class="graphic-player"><i></i><b></b><span>10</span></div>
              {:else}<div class="graphic-cup">✳</div>{/if}
            </div>
            <div class="card-bottom"><div><h3>{pillar.title}</h3><p>{pillar.description}</p></div><span class="card-arrow">↗</span></div>
          </a>
        {/each}
      </div>
      <div class="universe-foot"><span>FUTEBOL + FUTSAL</span><span>DO DISTRITAL AO NACIONAL</span><span>SEM DEIXAR NINGUÉM DE FORA</span></div>
    </section>

    <section class="territory" id="territorio">
      <div class="territory-head">
        <div><div class="section-label"><span>03 / O NOSSO MAPA</span><span>{municipalityNames.length} CONCELHOS</span></div><h2>Da serra<br />ao <em>interior.</em></h2></div>
        <p>Um território diverso, unido pela mesma paixão. Acompanhamos clubes e competições em todos os concelhos do distrito.</p>
      </div>
      <div class="territory-layout">
        <div class="territory-graphic" aria-label="Representação gráfica dos onze concelhos">
          <div class="map-orbit orbit-one"></div><div class="map-orbit orbit-two"></div>
          <div class="map-core">DA<span>✳</span></div>
          <div class="map-node n1">01</div><div class="map-node n2">02</div><div class="map-node n3">03</div>
          <div class="map-node n4">04</div><div class="map-node n5">05</div><div class="map-node n6">06</div>
          <div class="map-node n7">07</div><div class="map-node n8">08</div><div class="map-node n9">09</div>
          <div class="map-node n10">10</div><div class="map-node n11">11</div>
          <span class="map-note">CASTELO BRANCO<br />39°49' N — 07°29' W</span>
        </div>
        <div class="municipality-list">
          {#each municipalityNames as municipality, i}
            <div class="municipality"><span>{String(i + 1).padStart(2, '0')}</span><strong>{municipality}</strong><b>↗</b></div>
          {/each}
        </div>
      </div>
    </section>

    <section class="build-banner">
      <div class="build-symbol">✳</div>
      <div><span>ESTAMOS A PREPARAR O TERRENO</span><h2>Em breve,<br /><em>tudo em jogo.</em></h2></div>
      <div class="build-status"><span class={data.apiStatus === "operacional" ? "status-dot online" : "status-dot"}></span><span>API {data.apiStatus}</span><small>PLATAFORMA EM CONSTRUÇÃO</small></div>
    </section>
  </main>

  <footer>
    <a class="footer-brand" href="/">DESPORTO<br />ALBICASTRENSE<span>.</span></a>
    <div class="footer-note">FEITO NO DISTRITO.<br />PARA O DISTRITO.</div>
    <div class="footer-meta"><span>CASTELO BRANCO · PORTUGAL</span><span>© 2026 DESPORTO ALBICASTRENSE</span></div>
    <a class="back-top" href="#top" onclick={() => window.scrollTo({ top: 0, behavior: 'smooth' })}>↑</a>
  </footer>
</div>