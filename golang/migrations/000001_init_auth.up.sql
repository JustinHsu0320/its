-- 000001_init_auth.up.sql — 認證使用者（對齊 set-usc auth_user，含密碼政策欄位）
CREATE TABLE IF NOT EXISTS auth_user (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email                TEXT NOT NULL UNIQUE,
    password_hash        TEXT NOT NULL,
    display_name         TEXT,
    is_active            BOOLEAN NOT NULL DEFAULT true,
    last_login_at        TIMESTAMPTZ,
    password_changed_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    must_change_password BOOLEAN NOT NULL DEFAULT false,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at           TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_auth_user_email      ON auth_user (email) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_auth_user_deleted_at ON auth_user (deleted_at);

-- Refresh / access JTI 主要存 KeyDB；此表為備用黑名單。
CREATE TABLE IF NOT EXISTS auth_token_blacklist (
    jti        TEXT PRIMARY KEY,
    expired_at TIMESTAMPTZ NOT NULL
);
