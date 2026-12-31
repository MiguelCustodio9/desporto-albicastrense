-- Corrige o esquema da autenticacao e das sugestoes para o modelo publico
-- definitivo (utilizadores comuns e administradores, sem representantes de clubes).
-- A migracao 0005 antiga foi aplicada antes da sua versao final.
-- Os dados existentes sao preservados; a tabela club_memberships estava vazia
-- no momento da correcao e deixa de fazer parte do modelo.

BEGIN;

-- Papeis definitivos: admin e user.
ALTER TABLE users
    ALTER COLUMN role SET DEFAULT 'user';

ALTER TABLE users
    DROP CONSTRAINT users_role_check;

ALTER TABLE users
    ADD CONSTRAINT users_role_check
    CHECK (role IN ('admin', 'user'));

ALTER TABLE users
    ADD CONSTRAINT users_active_requires_verified_email
    CHECK (status <> 'active' OR email_verified_at IS NOT NULL);

-- Tokens de verificacao de email: apenas o hash do token e guardado.
CREATE TABLE email_verification_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    CONSTRAINT email_verification_expiry CHECK (expires_at > created_at)
);

CREATE INDEX idx_email_verification_user
    ON email_verification_tokens (user_id, expires_at);

-- Sugestoes podem incidir sobre qualquer entidade, nao apenas clubes.
ALTER TABLE content_submissions
    ALTER COLUMN club_id DROP NOT NULL;

ALTER TABLE content_submissions
    DROP CONSTRAINT content_submissions_club_id_fkey;

ALTER TABLE content_submissions
    ADD CONSTRAINT content_submissions_club_id_fkey
    FOREIGN KEY (club_id) REFERENCES clubs(id) ON DELETE SET NULL;

ALTER TABLE content_submissions
    ADD COLUMN summary TEXT NOT NULL DEFAULT 'Sugestao migrada';

ALTER TABLE content_submissions
    ADD COLUMN description TEXT NOT NULL DEFAULT 'Registo migrado de uma versao anterior.';

ALTER TABLE content_submissions
    ADD COLUMN source_url TEXT;

ALTER TABLE content_submissions
    ALTER COLUMN payload SET DEFAULT '{}'::jsonb;

ALTER TABLE content_submissions
    ADD CONSTRAINT content_submissions_summary_nonempty
        CHECK (length(trim(summary)) BETWEEN 5 AND 180),
    ADD CONSTRAINT content_submissions_description_nonempty
        CHECK (length(trim(description)) BETWEEN 10 AND 5000),
    ADD CONSTRAINT content_submissions_source_url_length
        CHECK (source_url IS NULL OR length(source_url) <= 2048);

-- Mantem os indices antigos e acrescenta os necessarios ao modelo atual.
CREATE INDEX idx_content_submissions_submitter
    ON content_submissions (submitted_by, submitted_at DESC);

-- Esta tabela pertencia ao modelo abandonado de representantes de clubes.
-- A verificacao previa confirmou que nao contem registos.
DROP TABLE club_memberships;

COMMIT;
