-- users table
CREATE TABLE if NOT EXISTS users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    role VARCHAR(20) NOT NULL DEFAULT 'user' CHECK (role IN ('user', 'admin')),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- services tables
CREATE TABLE if NOT EXISTS services (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Append-only audit log for state-changing administrative actions. The actor
-- is the authenticated administrator; details never contain secrets or tokens.
CREATE TABLE if NOT EXISTS admin_audit_log (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_user_id BIGINT NOT NULL,
    actor_email VARCHAR(255) NOT NULL,
    action VARCHAR(64) NOT NULL,
    target_type VARCHAR(32) NOT NULL,
    target_id BIGINT NOT NULL,
    details TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT admin_audit_log_actor_fk
        FOREIGN KEY (actor_user_id)
        REFERENCES users(id)
        ON DELETE RESTRICT
);

CREATE OR REPLACE FUNCTION prevent_admin_audit_log_mutation()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'admin_audit_log is append-only';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER admin_audit_log_append_only
BEFORE UPDATE OR DELETE ON admin_audit_log
FOR EACH ROW EXECUTE FUNCTION prevent_admin_audit_log_mutation();

CREATE TABLE if NOT EXISTS service_connections (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    service_id BIGINT NOT NULL,
    external_account_id VARCHAR(255) NOT NULL,
    account_name VARCHAR(255) NOT NULL,
    access_token TEXT NOT NULL,
    token_expires_at TIMESTAMP WITH TIME ZONE,

    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT user_id_fk
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE,

    CONSTRAINT service_id_fk
        FOREIGN KEY (service_id)
        REFERENCES services(id)
        ON DELETE CASCADE
);

-- AREA-managed GitHub webhooks. No credentials are stored here: the OAuth
-- token lives in service_connections and the webhook secret is read from the
-- environment. One webhook per repository per GitHub connection.
CREATE TABLE if NOT EXISTS webhook_subscriptions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    service_connection_id BIGINT NOT NULL,
    repository_id BIGINT NOT NULL,
    repository_name VARCHAR(255) NOT NULL,
    webhook_id BIGINT NOT NULL,

    CONSTRAINT webhook_subscriptions_connection_fk
        FOREIGN KEY (service_connection_id)
        REFERENCES service_connections(id)
        ON DELETE CASCADE,

    CONSTRAINT webhook_subscriptions_connection_repo_uq
        UNIQUE (service_connection_id, repository_id)
);

-- Discord incoming webhooks installed by AREA. The webhook token is a secret:
-- it is stored so reactions can post messages, but it is never returned by an
-- API response. One webhook per Discord connection and channel.
CREATE TABLE if NOT EXISTS discord_webhooks (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    service_connection_id BIGINT NOT NULL,
    channel_id BIGINT NOT NULL,
    channel_name VARCHAR(255) NOT NULL DEFAULT '',
    webhook_id BIGINT NOT NULL,
    webhook_token TEXT NOT NULL,

    CONSTRAINT discord_webhooks_connection_fk
        FOREIGN KEY (service_connection_id)
        REFERENCES service_connections(id)
        ON DELETE CASCADE,

    CONSTRAINT discord_webhooks_connection_channel_uq
        UNIQUE (service_connection_id, channel_id)
);

-- Channels whose messages may trigger AREA workflows for a Discord user.
-- The bot receives every message in its guilds; this allowlist is what makes
-- the triggers per-user and per-channel. No credentials are stored here.
CREATE TABLE if NOT EXISTS discord_channel_subscriptions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    service_connection_id BIGINT NOT NULL,
    guild_id BIGINT NOT NULL,
    channel_id BIGINT NOT NULL,
    channel_name VARCHAR(255) NOT NULL DEFAULT '',

    CONSTRAINT discord_channel_subscriptions_connection_fk
        FOREIGN KEY (service_connection_id)
        REFERENCES service_connections(id)
        ON DELETE CASCADE,

    CONSTRAINT discord_channel_subscriptions_connection_channel_uq
        UNIQUE (service_connection_id, channel_id)
);

-- actions table
CREATE TABLE if NOT EXISTS actions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    name VARCHAR(20) NOT NULL,
    description VARCHAR(255),
    service_id BIGINT NOT NULL,

    CONSTRAINT actions_service_id_fk
        FOREIGN KEY (service_id)
        REFERENCES services(id)
        ON DELETE CASCADE,

    CONSTRAINT actions_service_name_uq
        UNIQUE (service_id, name)
);

-- conditions table
CREATE TABLE if NOT EXISTS conditions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    name VARCHAR(20) NOT NULL,
    description VARCHAR(255),
    service_id BIGINT NOT NULL,

    CONSTRAINT conditions_service_id_fk
        FOREIGN KEY (service_id)
        REFERENCES services(id)
        ON DELETE CASCADE,

    CONSTRAINT conditions_service_name_uq
        UNIQUE (service_id, name)
);

-- reactions table
CREATE TABLE if NOT EXISTS reactions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    name VARCHAR(20) NOT NULL,
    description VARCHAR(255),
    service_id BIGINT NOT NULL,

    CONSTRAINT reactions_service_id_fk
        FOREIGN KEY (service_id)
        REFERENCES services(id)
        ON DELETE CASCADE,

    CONSTRAINT reactions_service_name_uq
        UNIQUE (service_id, name)
);

-- workflows table
CREATE TABLE if NOT EXISTS workflows (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    owner_id BIGINT NOT NULL,
    name VARCHAR(20) NOT NULL,
    description VARCHAR(255),
    action_id BIGINT NOT NULL,
    condition_id BIGINT NULL,
    condition_keyword VARCHAR(255),
    reaction_true_id BIGINT NULL,
    reaction_false_id BIGINT NULL,

    CONSTRAINT owner_id_fk
        FOREIGN KEY (owner_id)
        REFERENCES users(id)
        ON DELETE CASCADE,

    CONSTRAINT action_id_fk
        FOREIGN KEY (action_id)
        REFERENCES actions(id)
        ON DELETE CASCADE,

    CONSTRAINT condition_id_fk
        FOREIGN KEY (condition_id)
        REFERENCES conditions(id)
        ON DELETE CASCADE,

    CONSTRAINT reaction_true_id_fk
        FOREIGN KEY (reaction_true_id)
        REFERENCES reactions(id)
        ON DELETE CASCADE,

    CONSTRAINT reaction_false_id_fk
        FOREIGN KEY (reaction_false_id)
        REFERENCES reactions(id)
        ON DELETE CASCADE,

    CHECK (
        (condition_id IS NULL AND reaction_true_id IS NOT NULL AND reaction_false_id IS NULL)
        OR
        (condition_id IS NOT NULL AND (
            reaction_true_id IS NOT NULL OR reaction_false_id IS NOT NULL
        ))
    )
);

-- Seeded administrator account for ENG-ADMIN. Support signs in with
-- admin@area.com / Area2026! through POST /login; no database access and no
-- public admin registration route are needed. The hash is bcrypt of Area2026!.
INSERT INTO users (email, password_hash, active, role)
VALUES ('admin@area.com', '$2a$10$QtZVKZdVsGLPBZUggXw/i.kxEx/CHCIVnhzn8vwy/ORqzmyk/QIVC', TRUE, 'admin')
ON CONFLICT (email) DO NOTHING;

-- updates functions
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- triggers
CREATE TRIGGER set_updated_at_users
BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER set_updated_at_services
BEFORE UPDATE ON services
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER set_updated_at_service_connections
BEFORE UPDATE ON service_connections
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER set_updated_at_actions
BEFORE UPDATE ON actions
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER set_updated_at_conditions
BEFORE UPDATE ON conditions
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER set_updated_at_reactions
BEFORE UPDATE ON reactions
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER set_updated_at_workflows
BEFORE UPDATE ON workflows
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER set_updated_at_webhook_subscriptions
BEFORE UPDATE ON webhook_subscriptions
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- CREATE TABLE if NOT EXISTS refresh_tokens (
--     id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
--     token TEXT NOT NULL,
--     expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
--     created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
--     updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
-- );
