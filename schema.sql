CREATE TABLE IF NOT EXISTS bot_global_config (
    id INT PRIMARY KEY DEFAULT 1,
    maintenance_mode BOOLEAN DEFAULT FALSE,
    status_interval_sec INT DEFAULT 10,
    status_presence TEXT DEFAULT 'dnd',
    statuses JSONB DEFAULT '[]'::jsonb,
    blacklisted_users JSONB DEFAULT '[]'::jsonb,
    blacklisted_guilds JSONB DEFAULT '[]'::jsonb,
    antinuke_bypass_guilds JSONB DEFAULT '[]'::jsonb,
    announced_guilds JSONB DEFAULT '[]'::jsonb,
    support_invite TEXT DEFAULT '',
    bot_invite TEXT DEFAULT ''
);

ALTER TABLE bot_global_config ADD COLUMN IF NOT EXISTS announced_guilds JSONB DEFAULT '[]'::jsonb;
ALTER TABLE bot_global_config ADD COLUMN IF NOT EXISTS status_presence TEXT DEFAULT 'dnd';
INSERT INTO bot_global_config (id) VALUES (1) ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS license_keys (
    license_key TEXT PRIMARY KEY,
    plan_type TEXT NOT NULL,
    duration_days INT NOT NULL,
    redeemed_guild_id TEXT DEFAULT '',
    redeemed_by TEXT DEFAULT '',
    redeemed_at TIMESTAMPTZ NULL,
    expires_at TIMESTAMPTZ NULL,
    revoked BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS guild_configs (
    guild_id TEXT PRIMARY KEY,
    prefix TEXT DEFAULT '!',
    password_hash TEXT DEFAULT '',
    failed_attempts INT DEFAULT 0,
    lockout_until TIMESTAMPTZ NULL,
    plan_tier TEXT DEFAULT 'locked',
    license_expires_at TIMESTAMPTZ NULL,
    custom_ai_api_key TEXT DEFAULT '',
    welcome_channel TEXT DEFAULT '',
    welcome_message TEXT DEFAULT 'Welcome to the server, {member}! We''re glad to have you here!',
    welcome_image TEXT DEFAULT '',
    welcome_dm BOOLEAN DEFAULT FALSE,
    goodbye_channel TEXT DEFAULT '',
    goodbye_message TEXT DEFAULT '{member} has left the server.',
    invite_tracking_channel TEXT DEFAULT '',
    drag_me_enabled BOOLEAN DEFAULT FALSE,
    afk_channel TEXT DEFAULT '',
    temp_vc_trigger TEXT DEFAULT '',
    temp_vc_category TEXT DEFAULT '',
    mention_dm BOOLEAN DEFAULT FALSE,
    nick_prefix TEXT DEFAULT '',
    nick_suffix TEXT DEFAULT '',
    common_role TEXT DEFAULT '',
    admin_approval_role TEXT DEFAULT '',
    ban_log_channel TEXT DEFAULT '',
    role_log_channel TEXT DEFAULT '',
    vc_log_channel TEXT DEFAULT '',
    msg_log_channel TEXT DEFAULT '',
    server_log_channel TEXT DEFAULT '',
    channel_status_channel TEXT DEFAULT '',
    channel_status_msg_id TEXT DEFAULT '',
    channel_status_interval INT DEFAULT 60,
    ticket_category TEXT DEFAULT '',
    ticket_staff_role TEXT DEFAULT '',
    ticket_one_per_user BOOLEAN DEFAULT TRUE,
    sec_badwords BOOLEAN DEFAULT FALSE,
    badwords_list JSONB DEFAULT '[]'::jsonb,
    sec_badwords_ai BOOLEAN DEFAULT FALSE,
    badwords_timeout_min INT DEFAULT 2,
    badwords_violation_at INT DEFAULT 3,
    sec_bot_protection BOOLEAN DEFAULT FALSE,
    allowed_bots JSONB DEFAULT '[]'::jsonb,
    bot_timeout_min INT DEFAULT 10,
    sec_url_protection BOOLEAN DEFAULT FALSE,
    allowed_url_channels JSONB DEFAULT '[]'::jsonb,
    url_timeout_min INT DEFAULT 5,
    url_violation_at INT DEFAULT 1,
    sec_attachment_protection BOOLEAN DEFAULT FALSE,
    allowed_attach_channels JSONB DEFAULT '[]'::jsonb,
    attach_timeout_min INT DEFAULT 5,
    attach_violation_at INT DEFAULT 1,
    sec_spam_protection BOOLEAN DEFAULT FALSE,
    spam_timeout_min INT DEFAULT 5,
    spam_violation_at INT DEFAULT 1,
    sec_webhook_protection BOOLEAN DEFAULT FALSE,
    allowed_webhooks JSONB DEFAULT '[]'::jsonb,
    webhook_timeout_min INT DEFAULT 10,
    sec_invite_protection BOOLEAN DEFAULT FALSE,
    invite_edit_protection BOOLEAN DEFAULT FALSE,
    official_invite TEXT DEFAULT '',
    allowed_invite_users JSONB DEFAULT '[]'::jsonb,
    sec_raid_protection BOOLEAN DEFAULT FALSE,
    raid_join_threshold INT DEFAULT 10,
    raid_account_age_hr INT DEFAULT 1,
    sec_antinuke BOOLEAN DEFAULT FALSE,
    antinuke_punishment TEXT DEFAULT 'ban',
    antinuke_whitelist JSONB DEFAULT '[]'::jsonb,
    sec_hierarchy_shield BOOLEAN DEFAULT FALSE,
    hierarchy_paused BOOLEAN DEFAULT FALSE,
    daily_ban_limit INT DEFAULT 3,
    daily_kick_limit INT DEFAULT 5,
    daily_timeout_limit INT DEFAULT 10,
    sec_verification BOOLEAN DEFAULT FALSE,
    verify_channel TEXT DEFAULT '',
    verified_role TEXT DEFAULT '',
    auto_verify_staff BOOLEAN DEFAULT TRUE,
    ratelimit_mode TEXT DEFAULT 'normal',
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS invite_tracking_channel TEXT DEFAULT '';
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS drag_me_enabled BOOLEAN DEFAULT FALSE;
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS admin_approval_role TEXT DEFAULT '';
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS badwords_timeout_min INT DEFAULT 2;
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS badwords_violation_at INT DEFAULT 3;
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS bot_timeout_min INT DEFAULT 10;
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS url_timeout_min INT DEFAULT 5;
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS url_violation_at INT DEFAULT 1;
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS attach_timeout_min INT DEFAULT 5;
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS attach_violation_at INT DEFAULT 1;
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS spam_timeout_min INT DEFAULT 5;
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS spam_violation_at INT DEFAULT 1;
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS webhook_timeout_min INT DEFAULT 10;
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS invite_edit_protection BOOLEAN DEFAULT FALSE;
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS allowed_invite_users JSONB DEFAULT '[]'::jsonb;
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS raid_join_threshold INT DEFAULT 10;
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS raid_account_age_hr INT DEFAULT 1;
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS hierarchy_paused BOOLEAN DEFAULT FALSE;
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS auto_verify_staff BOOLEAN DEFAULT TRUE;
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS channel_status_channel TEXT DEFAULT '';
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS channel_status_msg_id TEXT DEFAULT '';
ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS channel_status_interval INT DEFAULT 60;

CREATE TABLE IF NOT EXISTS guild_backups (
    id SERIAL PRIMARY KEY,
    guild_id TEXT NOT NULL,
    slot INT NOT NULL,
    backup_name TEXT NOT NULL,
    snapshot JSONB NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT uq_guild_backup_slot UNIQUE (guild_id, slot)
);
