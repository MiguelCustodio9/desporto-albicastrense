-- Desporto Albicastrense: esquema inicial.
-- Os dados públicos e os registos editoriais terão proveniência e validação.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE municipalities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    slug TEXT NOT NULL UNIQUE
);

INSERT INTO municipalities (name, slug) VALUES
('Castelo Branco','castelo-branco'), ('Covilhã','covilha'), ('Fundão','fundao'),
('Belmonte','belmonte'), ('Penamacor','penamacor'), ('Idanha-a-Nova','idanha-a-nova'),
('Oleiros','oleiros'), ('Proença-a-Nova','proenca-a-nova'), ('Sertã','serta'),
('Vila de Rei','vila-de-rei'), ('Vila Velha de Ródão','vila-velha-de-rodao');

CREATE TABLE modalities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE CHECK (name IN ('Futebol','Futsal'))
);
INSERT INTO modalities (name) VALUES ('Futebol'), ('Futsal');

CREATE TABLE clubs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    municipality_id UUID REFERENCES municipalities(id),
    founded_year SMALLINT,
    website_url TEXT,
    crest_url TEXT,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','verified','archived')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE seasons (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    starts_on DATE,
    ends_on DATE
);

CREATE TABLE teams (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    club_id UUID NOT NULL REFERENCES clubs(id),
    modality_id UUID NOT NULL REFERENCES modalities(id),
    season_id UUID NOT NULL REFERENCES seasons(id),
    name TEXT NOT NULL,
    gender TEXT NOT NULL CHECK (gender IN ('male','female','mixed')),
    age_group TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (club_id, modality_id, season_id, name)
);

CREATE TABLE competitions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    modality_id UUID NOT NULL REFERENCES modalities(id),
    season_id UUID NOT NULL REFERENCES seasons(id),
    organizer TEXT,
    level TEXT NOT NULL DEFAULT 'district' CHECK (level IN ('district','national','other')),
    gender TEXT NOT NULL CHECK (gender IN ('male','female','mixed')),
    age_group TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','published','archived'))
);

CREATE TABLE matches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    competition_id UUID REFERENCES competitions(id),
    home_team_id UUID NOT NULL REFERENCES teams(id),
    away_team_id UUID NOT NULL REFERENCES teams(id),
    kickoff_at TIMESTAMPTZ,
    venue TEXT,
    home_score SMALLINT CHECK (home_score >= 0),
    away_score SMALLINT CHECK (away_score >= 0),
    status TEXT NOT NULL DEFAULT 'scheduled'
        CHECK (status IN ('scheduled','live','finished','postponed','cancelled')),
    source_name TEXT,
    validation_status TEXT NOT NULL DEFAULT 'unverified'
        CHECK (validation_status IN ('unverified','submitted','verified','rejected')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_teams_season ON teams(season_id);
CREATE INDEX idx_matches_kickoff ON matches(kickoff_at);
CREATE INDEX idx_matches_home_team ON matches(home_team_id);
CREATE INDEX idx_matches_away_team ON matches(away_team_id);
