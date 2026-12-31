-- Contas públicas, autenticação e sugestões sujeitas a aprovação administrativa.
-- Não existem contas de representantes nem permissões de gestão por clube.
-- A API deve gerar password_hash com Argon2id e token_hash com SHA-256.

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT NOT NULL,
    display_name TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'user'
        CHECK (role IN ('admin', 'user')),
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'active', 'disabled')),
    email_verified_at TIMESTAMPTZ,
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT users_email_lowercase CHECK (email = lower(email)),
    CONSTRAINT users_email_nonempty CHECK (length(trim(email)) > 3),
    CONSTRAINT users_display_name_nonempty CHECK (length(trim(display_name)) > 1),
    CONSTRAINT users_password_hash_nonempty CHECK (length(password_hash) > 20),
    CONSTRAINT users_active_requires_verified_email CHECK (
        status <> 'active' OR email_verified_at IS NOT NULL
    )
);

CREATE UNIQUE INDEX idx_users_email_unique ON users (email);
CREATE INDEX idx_users_role_status ON users (role, status);

CREATE TABLE email_verification_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    CONSTRAINT email_verification_expiry CHECK (expires_at > created_at)
);

CREATE INDEX idx_email_verification_user ON email_verification_tokens (user_id, expires_at);

CREATE TABLE user_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    user_agent TEXT,
    ip_address INET,
    CONSTRAINT user_sessions_expiry_after_creation CHECK (expires_at > created_at)
);

CREATE INDEX idx_user_sessions_user_expiry ON user_sessions (user_id, expires_at);
CREATE INDEX idx_user_sessions_active ON user_sessions (expires_at) WHERE revoked_at IS NULL;

CREATE TABLE content_submissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    submitted_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    club_id UUID REFERENCES clubs(id) ON DELETE SET NULL,
    content_type TEXT NOT NULL
        CHECK (content_type IN ('club', 'team', 'player', 'staff', 'competition', 'match', 'news', 'photo')),
    summary TEXT NOT NULL,
    description TEXT NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    source_url TEXT,
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'approved', 'rejected', 'withdrawn')),
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    reviewed_at TIMESTAMPTZ,
    reviewed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    review_note TEXT,
    CONSTRAINT content_submissions_summary_nonempty CHECK (length(trim(summary)) BETWEEN 5 AND 180),
    CONSTRAINT content_submissions_description_nonempty CHECK (length(trim(description)) BETWEEN 10 AND 5000),
    CONSTRAINT content_submissions_payload_object CHECK (jsonb_typeof(payload) = 'object'),
    CONSTRAINT content_submissions_source_url_length CHECK (source_url IS NULL OR length(source_url) <= 2048),
    CONSTRAINT content_submissions_review_consistency CHECK (
        (status IN ('pending', 'withdrawn') AND reviewed_at IS NULL)
        OR (status IN ('approved', 'rejected') AND reviewed_at IS NOT NULL)
    )
);

CREATE INDEX idx_content_submissions_queue ON content_submissions (status, submitted_at DESC);
CREATE INDEX idx_content_submissions_club ON content_submissions (club_id, submitted_at DESC);
CREATE INDEX idx_content_submissions_submitter ON content_submissions (submitted_by, submitted_at DESC);

CREATE TABLE admin_audit_log (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    entity_id UUID,
    details JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT admin_audit_log_details_object CHECK (jsonb_typeof(details) = 'object')
);

CREATE INDEX idx_admin_audit_log_created ON admin_audit_log (created_at DESC);
CREATE INDEX idx_admin_audit_log_actor ON admin_audit_log (actor_user_id, created_at DESC);
