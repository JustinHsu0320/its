-- 000002_rbac.up.sql — RBAC（角色 / 權限；資料由 app 啟動時 SeedDefaults 灌入）
CREATE TABLE IF NOT EXISTS rbac_role (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    role_name   TEXT NOT NULL UNIQUE,
    description TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at  TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS rbac_permission (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    resource    TEXT NOT NULL,
    action      TEXT NOT NULL,
    description TEXT,
    UNIQUE (resource, action)
);

CREATE TABLE IF NOT EXISTS rbac_role_permission (
    role_id       UUID NOT NULL REFERENCES rbac_role(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES rbac_permission(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE IF NOT EXISTS rbac_user_role (
    user_id UUID NOT NULL REFERENCES auth_user(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES rbac_role(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);
