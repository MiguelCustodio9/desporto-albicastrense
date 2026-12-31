-- 0002: proveniência dos clubes e modalidades praticadas.
-- Registos iniciais identificados em competições 2026/27.
-- Todos entram como pending; a publicação exige validação editorial.

CREATE TABLE club_modalities (
    club_id UUID NOT NULL REFERENCES clubs(id) ON DELETE CASCADE,
    modality_id UUID NOT NULL REFERENCES modalities(id),
    PRIMARY KEY (club_id, modality_id)
);

CREATE TABLE club_sources (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    club_id UUID NOT NULL REFERENCES clubs(id) ON DELETE CASCADE,
    source_name TEXT NOT NULL,
    source_url TEXT NOT NULL,
    source_type TEXT NOT NULL DEFAULT 'secondary',
    notes TEXT,
    checked_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (club_id, source_name, source_url)
);

CREATE INDEX idx_club_sources_club ON club_sources(club_id);
CREATE INDEX idx_club_modalities_modality ON club_modalities(modality_id);

-- Clubes identificados no futebol sénior da Liga CRP AFCB 2026/27.
WITH seed(name, slug, municipality_slug, modality_name) AS (
    VALUES
    ('ACR Atalaia do Campo', 'acr-atalaia-do-campo', 'fundao', 'Futebol'),
    ('ADC Pedrógão de São Pedro', 'adc-pedrogao-de-sao-pedro', 'penamacor', 'Futebol'),
    ('ARC Oleiros', 'arc-oleiros', 'oleiros', 'Futebol'),
    ('GD Águias do Moradal', 'gd-aguias-do-moradal', 'oleiros', 'Futebol'),
    ('CA Fundão', 'ca-fundao', 'fundao', 'Futebol'),
    ('GD Vitória de Sernache B', 'gd-vitoria-de-sernache-b', 'serta', 'Futebol'),
    ('CU Idanhense', 'cu-idanhense', 'idanha-a-nova', 'Futebol'),
    ('CD Alcains', 'cd-alcains', 'castelo-branco', 'Futebol'),
    ('ADC Proença-a-Nova', 'adc-proenca-a-nova', 'proenca-a-nova', 'Futebol'),
    ('UD Belmonte', 'ud-belmonte', 'belmonte', 'Futebol'),
    ('ACRD Cabeçudo', 'acrd-cabecudo', 'serta', 'Futebol'),

    -- Clubes participantes identificados na AF Castelo Branco Futsal 1.ª Divisão 2026/27.
    ('ACD Ladoeiro', 'acd-ladoeiro', 'idanha-a-nova', 'Futsal'),
    ('UD Cariense', 'ud-cariense', 'belmonte', 'Futsal'),
    ('Carvalhal Formoso', 'carvalhal-formoso', 'belmonte', 'Futsal'),
    ('Carvalhense FC', 'carvalhense-fc', 'covilha', 'Futsal'),
    ('CB Oleiros', 'cb-oleiros', 'oleiros', 'Futsal'),
    ('CP Ferro', 'cp-ferro', 'covilha', 'Futsal'),
    ('GD Mata', 'gd-mata', NULL, 'Futsal'),
    ('GDAC Bouça', 'gdac-bouca', NULL, 'Futsal'),
    ('Juventude do Peso', 'juventude-do-peso', 'covilha', 'Futsal'),
    ('NJ Proença-a-Nova', 'nj-proenca-a-nova', 'proenca-a-nova', 'Futsal'),
    ('Penamacorense', 'penamacorense', 'penamacor', 'Futsal'),
    ('SL Águias do Dominguiso', 'sl-aguias-do-dominguiso', 'covilha', 'Futsal')
),
inserted AS (
    INSERT INTO clubs (name, slug, municipality_id, status)
    SELECT s.name, s.slug, m.id, 'pending'
    FROM seed s
    LEFT JOIN municipalities m ON m.slug = s.municipality_slug
    ON CONFLICT (slug) DO NOTHING
    RETURNING id, slug
)
INSERT INTO club_modalities (club_id, modality_id)
SELECT c.id, md.id
FROM clubs c
JOIN seed s ON s.slug = c.slug
JOIN modalities md ON md.name = s.modality_name
ON CONFLICT DO NOTHING;

-- Fontes partilhadas: a presença numa competição é evidência de atividade,
-- não valida por si só o nome legal, sede ou todos os escalões do clube.
WITH source_rows(slug, source_name, source_url, source_type, notes) AS (
    VALUES
    ('acr-atalaia-do-campo', 'A Voz de Castelo Branco — sorteio futebol sénior 2026/27', 'https://avozdecastelobranco.sapo.pt/noticias/af-castelo-branco-realiza-sorteio-das-provas-de-futebol-senior', 'competition_report', 'Lista de 11 participantes da Liga CRP 2026/27; artigo identifica a AFCB como organizadora.'),
    ('adc-pedrogao-de-sao-pedro', 'A Voz de Castelo Branco — sorteio futebol sénior 2026/27', 'https://avozdecastelobranco.sapo.pt/noticias/af-castelo-branco-realiza-sorteio-das-provas-de-futebol-senior', 'competition_report', 'Lista de 11 participantes da Liga CRP 2026/27.'),
    ('arc-oleiros', 'A Voz de Castelo Branco — sorteio futebol sénior 2026/27', 'https://avozdecastelobranco.sapo.pt/noticias/af-castelo-branco-realiza-sorteio-das-provas-de-futebol-senior', 'competition_report', 'Lista de 11 participantes da Liga CRP 2026/27.'),
    ('gd-aguias-do-moradal', 'A Voz de Castelo Branco — sorteio futebol sénior 2026/27', 'https://avozdecastelobranco.sapo.pt/noticias/af-castelo-branco-realiza-sorteio-das-provas-de-futebol-senior', 'competition_report', 'Lista de 11 participantes da Liga CRP 2026/27.'),
    ('ca-fundao', 'A Voz de Castelo Branco — sorteio futebol sénior 2026/27', 'https://avozdecastelobranco.sapo.pt/noticias/af-castelo-branco-realiza-sorteio-das-provas-de-futebol-senior', 'competition_report', 'Lista de 11 participantes da Liga CRP 2026/27.'),
    ('gd-vitoria-de-sernache-b', 'A Voz de Castelo Branco — sorteio futebol sénior 2026/27', 'https://avozdecastelobranco.sapo.pt/noticias/af-castelo-branco-realiza-sorteio-das-provas-de-futebol-senior', 'competition_report', 'Lista de 11 participantes da Liga CRP 2026/27.'),
    ('cu-idanhense', 'A Voz de Castelo Branco — sorteio futebol sénior 2026/27', 'https://avozdecastelobranco.sapo.pt/noticias/af-castelo-branco-realiza-sorteio-das-provas-de-futebol-senior', 'competition_report', 'Lista de 11 participantes da Liga CRP 2026/27.'),
    ('cd-alcains', 'A Voz de Castelo Branco — sorteio futebol sénior 2026/27', 'https://avozdecastelobranco.sapo.pt/noticias/af-castelo-branco-realiza-sorteio-das-provas-de-futebol-senior', 'competition_report', 'Lista de 11 participantes da Liga CRP 2026/27.'),
    ('adc-proenca-a-nova', 'A Voz de Castelo Branco — sorteio futebol sénior 2026/27', 'https://avozdecastelobranco.sapo.pt/noticias/af-castelo-branco-realiza-sorteio-das-provas-de-futebol-senior', 'competition_report', 'Lista de 11 participantes da Liga CRP 2026/27.'),
    ('ud-belmonte', 'A Voz de Castelo Branco — sorteio futebol sénior 2026/27', 'https://avozdecastelobranco.sapo.pt/noticias/af-castelo-branco-realiza-sorteio-das-provas-de-futebol-senior', 'competition_report', 'Lista de 11 participantes da Liga CRP 2026/27.'),
    ('acrd-cabecudo', 'A Voz de Castelo Branco — sorteio futebol sénior 2026/27', 'https://avozdecastelobranco.sapo.pt/noticias/af-castelo-branco-realiza-sorteio-das-provas-de-futebol-senior', 'competition_report', 'Lista de 11 participantes da Liga CRP 2026/27.'),

    ('acd-ladoeiro', 'Zerozero — AF Castelo Branco Futsal 1.ª Divisão 2026/27', 'https://www.zerozero.pt/edicao/af-castelo-branco-futsal-1-divisao-2026-27/225654/equipas', 'competition_index', 'Participante listado na edição 2026/27.'),
    ('ud-cariense', 'Zerozero — AF Castelo Branco Futsal 1.ª Divisão 2026/27', 'https://www.zerozero.pt/edicao/af-castelo-branco-futsal-1-divisao-2026-27/225654/equipas', 'competition_index', 'Participante listado na edição 2026/27.'),
    ('carvalhal-formoso', 'Zerozero — AF Castelo Branco Futsal 1.ª Divisão 2026/27', 'https://www.zerozero.pt/edicao/af-castelo-branco-futsal-1-divisao-2026-27/225654/equipas', 'competition_index', 'Participante listado na edição 2026/27.'),
    ('carvalhense-fc', 'Zerozero — AF Castelo Branco Futsal 1.ª Divisão 2026/27', 'https://www.zerozero.pt/edicao/af-castelo-branco-futsal-1-divisao-2026-27/225654/equipas', 'competition_index', 'Participante listado na edição 2026/27.'),
    ('cb-oleiros', 'Zerozero — AF Castelo Branco Futsal 1.ª Divisão 2026/27', 'https://www.zerozero.pt/edicao/af-castelo-branco-futsal-1-divisao-2026-27/225654/equipas', 'competition_index', 'Participante listado na edição 2026/27.'),
    ('cp-ferro', 'Zerozero — AF Castelo Branco Futsal 1.ª Divisão 2026/27', 'https://www.zerozero.pt/edicao/af-castelo-branco-futsal-1-divisao-2026-27/225654/equipas', 'competition_index', 'Participante listado na edição 2026/27.'),
    ('gd-mata', 'Zerozero — AF Castelo Branco Futsal 1.ª Divisão 2026/27', 'https://www.zerozero.pt/edicao/af-castelo-branco-futsal-1-divisao-2026-27/225654/equipas', 'competition_index', 'Participante listado na edição 2026/27; concelho por confirmar.'),
    ('gdac-bouca', 'Zerozero — AF Castelo Branco Futsal 1.ª Divisão 2026/27', 'https://www.zerozero.pt/edicao/af-castelo-branco-futsal-1-divisao-2026-27/225654/equipas', 'competition_index', 'Participante listado na edição 2026/27; concelho por confirmar.'),
    ('juventude-do-peso', 'Zerozero — AF Castelo Branco Futsal 1.ª Divisão 2026/27', 'https://www.zerozero.pt/edicao/af-castelo-branco-futsal-1-divisao-2026-27/225654/equipas', 'competition_index', 'Participante listado na edição 2026/27.'),
    ('nj-proenca-a-nova', 'Zerozero — AF Castelo Branco Futsal 1.ª Divisão 2026/27', 'https://www.zerozero.pt/edicao/af-castelo-branco-futsal-1-divisao-2026-27/225654/equipas', 'competition_index', 'Participante listado na edição 2026/27.'),
    ('penamacorense', 'Zerozero — AF Castelo Branco Futsal 1.ª Divisão 2026/27', 'https://www.zerozero.pt/edicao/af-castelo-branco-futsal-1-divisao-2026-27/225654/equipas', 'competition_index', 'Participante listado na edição 2026/27.'),
    ('sl-aguias-do-dominguiso', 'Zerozero — AF Castelo Branco Futsal 1.ª Divisão 2026/27', 'https://www.zerozero.pt/edicao/af-castelo-branco-futsal-1-divisao-2026-27/225654/equipas', 'competition_index', 'Participante listado na edição 2026/27.')
)
INSERT INTO club_sources (club_id, source_name, source_url, source_type, notes)
SELECT c.id, s.source_name, s.source_url, s.source_type, s.notes
FROM source_rows s
JOIN clubs c ON c.slug = s.slug
ON CONFLICT (club_id, source_name, source_url) DO NOTHING;
