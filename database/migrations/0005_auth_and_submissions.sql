-- Autenticação, representação de clubes e fluxo de aprovação.
-- As palavras-passe são armazenadas apenas como hashes gerados pela API.
-- Tokens de sessão são armazenados como hashes SHA-256, nunca em texto simples.

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT NOT NULL,
    display_name TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'club_representative'
        CHECK (role IN ('admin', 'club_representative')),
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'active', 'disabled')),
    email_verified_at TIMESTAMPTZ,
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT users_email_lowercase CHECK (email = lower(email)),
    CONSTRAINT users_email_nonempty CHECK (length(trim(email)) > 3),
    CONSTRAINT users_display_name_nonempty CHECK (length(trim(display_name)) > 1),
    CONSTRAINT users_password_hash_nonempty CHECK (length(password_hash) > 20)
);

CREATE UNIQUE INDEX idx_users_email_unique ON users (email);
CREATE INDEX idx_users_role_status ON users (role, status);

CREATE TABLE club_memberships (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    club_id UUID NOT NULL REFERENCES clubs(id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'active', 'rejected', 'revoked')),
    requested_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    reviewed_at TIMESTAMPTZ,
    reviewed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    review_note TEXT,
    CONSTRAINT club_memberships_review_consistency CHECK (
        (status = 'pending' AND reviewed_at IS NULL)
        OR (status <> 'pending' AND reviewed_at IS NOT NULL)
    ),
    UNIQUE (user_id, club_id)
);

CREATE INDEX idx_club_memberships_club_status ON club_memberships (club_id, status);
CREATE INDEX idx_club_memberships_user_status ON club_memberships (user_id, status);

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
    club_id UUID NOT NULL REFERENCES clubs(id) ON DELETE RESTRICT,
    submitted_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    content_type TEXT NOT NULL
        CHECK (content_type IN ('club', 'team', 'player', 'staff', 'competition', 'match', 'news', 'photo')),
    payload JSONB NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'approved', 'rejected', 'withdrawn')),
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    reviewed_at TIMESTAMPTZ,
    reviewed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    review_note TEXT,
    CONSTRAINT content_submissions_payload_object CHECK (jsonb_typeof(payload) = 'object'),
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
