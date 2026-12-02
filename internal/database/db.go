package database

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type StatusItem struct {
	Emoji string `json:"emoji"`
	Text  string `json:"text"`
}

type GlobalConfig struct {
	MaintenanceMode      bool         `json:"maintenance_mode"`
	StatusIntervalSec    int          `json:"status_interval_sec"`
	StatusPresence       string       `json:"status_presence"`
	Statuses             []StatusItem `json:"statuses"`
	BlacklistedUsers     []string     `json:"blacklisted_users"`
	BlacklistedGuilds    []string     `json:"blacklisted_guilds"`
	AntiNukeBypassGuilds []string     `json:"antinuke_bypass_guilds"`
	AnnouncedGuilds      []string     `json:"announced_guilds"`
	SupportInvite        string       `json:"support_invite"`
	BotInvite            string       `json:"bot_invite"`
}

type LicenseRecord struct {
	Key             string    `json:"license_key"`
	PlanType        string    `json:"plan_type"`
	DurationDays    int       `json:"duration_days"`
	RedeemedGuildID string    `json:"redeemed_guild_id"`
	RedeemedBy      string    `json:"redeemed_by"`
	ExpiresAt       time.Time `json:"expires_at"`
	Revoked         bool      `json:"revoked"`
}

type GuildConfig struct {
	GuildID                 string    `json:"guild_id"`
	Prefix                  string    `json:"prefix"`
	PasswordHash            string    `json:"password_hash"`
	FailedAttempts          int       `json:"failed_attempts"`
	LockoutUntil            time.Time `json:"lockout_until"`
	PlanTier                string    `json:"plan_tier"`
	LicenseExpiresAt        time.Time `json:"license_expires_at"`
	CustomAIAPIKey          string    `json:"custom_ai_api_key"`
	WelcomeChannel          string    `json:"welcome_channel"`
	WelcomeMessage          string    `json:"welcome_message"`
	WelcomeImage            string    `json:"welcome_image"`
	WelcomeDM               bool      `json:"welcome_dm"`
	GoodbyeChannel          string    `json:"goodbye_channel"`
	GoodbyeMessage          string    `json:"goodbye_message"`
	InviteTrackingChannel   string    `json:"invite_tracking_channel"`
	DragMeEnabled           bool      `json:"drag_me_enabled"`
	AFKChannel              string    `json:"afk_channel"`
	TempVCTrigger           string    `json:"temp_vc_trigger"`
	TempVCCategory          string    `json:"temp_vc_category"`
	MentionDM               bool      `json:"mention_dm"`
	NickPrefix              string    `json:"nick_prefix"`
	NickSuffix              string    `json:"nick_suffix"`
	CommonRole              string    `json:"common_role"`
	AdminApprovalRole       string    `json:"admin_approval_role"`
	BanLogChannel           string    `json:"ban_log_channel"`
	RoleLogChannel          string    `json:"role_log_channel"`
	VCLogChannel            string    `json:"vc_log_channel"`
	MsgLogChannel           string    `json:"msg_log_channel"`
	ServerLogChannel        string    `json:"server_log_channel"`
	ChannelStatusChannel    string    `json:"channel_status_channel"`
	ChannelStatusMsgID      string    `json:"channel_status_msg_id"`
	ChannelStatusInterval   int       `json:"channel_status_interval"`
	TicketCategory          string    `json:"ticket_category"`
	TicketStaffRole         string    `json:"ticket_staff_role"`
	TicketOnePerUser        bool      `json:"ticket_one_per_user"`
	SecBadWords             bool      `json:"sec_badwords"`
	BadWordsList            []string  `json:"badwords_list"`
	SecBadWordsAI           bool      `json:"sec_badwords_ai"`
	BadWordsTimeoutMin      int       `json:"badwords_timeout_min"`
	BadWordsViolationAt     int       `json:"badwords_violation_at"`
	SecBotProtection        bool      `json:"sec_bot_protection"`
	AllowedBots             []string  `json:"allowed_bots"`
	BotTimeoutMin           int       `json:"bot_timeout_min"`
	SecURLProtection        bool      `json:"sec_url_protection"`
	AllowedURLChannels      []string  `json:"allowed_url_channels"`
	URLTimeoutMin           int       `json:"url_timeout_min"`
	URLViolationAt          int       `json:"url_violation_at"`
	SecAttachmentProtection bool      `json:"sec_attachment_protection"`
	AllowedAttachChannels   []string  `json:"allowed_attach_channels"`
	AttachTimeoutMin        int       `json:"attach_timeout_min"`
	AttachViolationAt       int       `json:"attach_violation_at"`
	SecSpamProtection       bool      `json:"sec_spam_protection"`
	SpamTimeoutMin          int       `json:"spam_timeout_min"`
	SpamViolationAt         int       `json:"spam_violation_at"`
	SecWebhookProtection    bool      `json:"sec_webhook_protection"`
	AllowedWebhooks         []string  `json:"allowed_webhooks"`
	WebhookTimeoutMin       int       `json:"webhook_timeout_min"`
	SecInviteProtection     bool      `json:"sec_invite_protection"`
	InviteEditProtection    bool      `json:"invite_edit_protection"`
	OfficialInvite          string    `json:"official_invite"`
	AllowedInviteUsers      []string  `json:"allowed_invite_users"`
	SecRaidProtection       bool      `json:"sec_raid_protection"`
	RaidJoinThreshold       int       `json:"raid_join_threshold"`
	RaidAccountAgeHr        int       `json:"raid_account_age_hr"`
	SecAntiNuke             bool      `json:"sec_antinuke"`
	AntiNukePunishment      string    `json:"antinuke_punishment"`
	AntiNukeWhitelist       []string  `json:"antinuke_whitelist"`
	SecHierarchyShield      bool      `json:"sec_hierarchy_shield"`
	HierarchyPaused         bool      `json:"hierarchy_paused"`
	DailyBanLimit           int       `json:"daily_ban_limit"`
	DailyKickLimit          int       `json:"daily_kick_limit"`
	DailyTimeoutLimit       int       `json:"daily_timeout_limit"`
	SecVerification         bool      `json:"sec_verification"`
	VerifyChannel           string    `json:"verify_channel"`
	VerifiedRole            string    `json:"verified_role"`
	AutoVerifyStaff         bool      `json:"auto_verify_staff"`
	RateLimitMode           string    `json:"ratelimit_mode"`
}

type Store struct {
	Pool         *pgxpool.Pool
	mu           sync.RWMutex
	Global       *GlobalConfig
	GuildCache   map[string]*GuildConfig
	LicenseCache map[string]*LicenseRecord
	UnlockedSes  map[string]time.Time
}

func NewStore(dbURL string) *Store {
	s := &Store{
		GuildCache:   make(map[string]*GuildConfig),
		LicenseCache: make(map[string]*LicenseRecord),
		UnlockedSes:  make(map[string]time.Time),
		Global: &GlobalConfig{
			StatusIntervalSec: 10,
			StatusPresence:    "dnd",
		},
	}

	if dbURL != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		pool, err := pgxpool.New(ctx, dbURL)
		if err != nil {
			log.Printf("[DB WARNING] Failed connecting to Postgres: %v", err)
		} else if err := pool.Ping(ctx); err != nil {
			log.Printf("[DB WARNING] Ping failed: %v", err)
		} else {
			s.Pool = pool
			log.Println("[DB] Connected to PostgreSQL successfully")
			s.EnsureSchema()
			s.LoadGlobalConfig()
		}
	}
	return s
}

func (s *Store) LoadGlobalConfig() {
	if s.Pool == nil {
		return
	}
	ctx := context.Background()
	var statusesRaw, blUsersRaw, blGuildsRaw, bypassRaw, annRaw []byte
	var gc GlobalConfig

	err := s.Pool.QueryRow(ctx, `
		SELECT maintenance_mode, status_interval_sec, COALESCE(status_presence, 'dnd'), statuses, blacklisted_users, blacklisted_guilds, antinuke_bypass_guilds, COALESCE(announced_guilds, '[]'::jsonb), support_invite, bot_invite
		FROM bot_global_config WHERE id = 1
	`).Scan(&gc.MaintenanceMode, &gc.StatusIntervalSec, &gc.StatusPresence, &statusesRaw, &blUsersRaw, &blGuildsRaw, &bypassRaw, &annRaw, &gc.SupportInvite, &gc.BotInvite)
	if err != nil {
		return
	}
	_ = json.Unmarshal(statusesRaw, &gc.Statuses)
	_ = json.Unmarshal(blUsersRaw, &gc.BlacklistedUsers)
	_ = json.Unmarshal(blGuildsRaw, &gc.BlacklistedGuilds)
	_ = json.Unmarshal(bypassRaw, &gc.AntiNukeBypassGuilds)
	_ = json.Unmarshal(annRaw, &gc.AnnouncedGuilds)

	s.mu.Lock()
	s.Global = &gc
	s.mu.Unlock()
}

func (s *Store) SaveGlobalConfig() {
	s.mu.RLock()
	gc := s.Global
	s.mu.RUnlock()
	if s.Pool == nil {
		return
	}
	statusesRaw, _ := json.Marshal(gc.Statuses)
	blUsersRaw, _ := json.Marshal(gc.BlacklistedUsers)
	blGuildsRaw, _ := json.Marshal(gc.BlacklistedGuilds)
	bypassRaw, _ := json.Marshal(gc.AntiNukeBypassGuilds)
	annRaw, _ := json.Marshal(gc.AnnouncedGuilds)

	_, _ = s.Pool.Exec(context.Background(), `
		UPDATE bot_global_config
		SET maintenance_mode=$1, status_interval_sec=$2, status_presence=$3, statuses=$4, blacklisted_users=$5, blacklisted_guilds=$6, antinuke_bypass_guilds=$7, announced_guilds=$8, support_invite=$9, bot_invite=$10
		WHERE id=1
	`, gc.MaintenanceMode, gc.StatusIntervalSec, gc.StatusPresence, statusesRaw, blUsersRaw, blGuildsRaw, bypassRaw, annRaw, gc.SupportInvite, gc.BotInvite)
}

func (s *Store) HasAnnouncedGuild(guildID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, id := range s.Global.AnnouncedGuilds {
		if id == guildID {
			return true
		}
	}
	return false
}

func (s *Store) MarkGuildAnnounced(guildID string) {
	s.mu.Lock()
	for _, id := range s.Global.AnnouncedGuilds {
		if id == guildID {
			s.mu.Unlock()
			return
		}
	}
	s.Global.AnnouncedGuilds = append(s.Global.AnnouncedGuilds, guildID)
	s.mu.Unlock()
	s.SaveGlobalConfig()
}

func (s *Store) GetGuild(guildID string) *GuildConfig {
	s.mu.RLock()
	if g, ok := s.GuildCache[guildID]; ok {
		s.mu.RUnlock()
		return g
	}
	s.mu.RUnlock()

	g := &GuildConfig{
		GuildID:               guildID,
		Prefix:                "!",
		PlanTier:              "locked",
		WelcomeMessage:        "Welcome to the server, {member}! We're glad to have you here!",
		GoodbyeMessage:        "{member} has left the server.",
		TicketOnePerUser:      true,
		BadWordsTimeoutMin:    2,
		BadWordsViolationAt:   3,
		BotTimeoutMin:         10,
		URLTimeoutMin:         5,
		URLViolationAt:        1,
		AttachTimeoutMin:      5,
		AttachViolationAt:     1,
		SpamTimeoutMin:        5,
		SpamViolationAt:       1,
		WebhookTimeoutMin:     10,
		RaidJoinThreshold:     10,
		RaidAccountAgeHr:      1,
		AntiNukePunishment:    "ban",
		DailyBanLimit:         3,
		DailyKickLimit:        5,
		DailyTimeoutLimit:     10,
		AutoVerifyStaff:       true,
		RateLimitMode:         "normal",
		ChannelStatusInterval: 60,
	}

	if s.Pool != nil {
		var data []byte
		err := s.Pool.QueryRow(context.Background(), `SELECT row_to_json(t) FROM guild_configs t WHERE guild_id=$1`, guildID).Scan(&data)
		if err == nil {
			_ = json.Unmarshal(data, g)
		} else {
			_, _ = s.Pool.Exec(context.Background(), `INSERT INTO guild_configs (guild_id) VALUES ($1) ON CONFLICT DO NOTHING`, guildID)
		}
	}

	s.mu.Lock()
	s.GuildCache[guildID] = g
	s.mu.Unlock()
	return g
}

func (s *Store) SaveGuild(g *GuildConfig) {
	s.mu.Lock()
	s.GuildCache[g.GuildID] = g
	s.mu.Unlock()

	if s.Pool == nil {
		return
	}
	bw, _ := json.Marshal(g.BadWordsList)
	ab, _ := json.Marshal(g.AllowedBots)
	au, _ := json.Marshal(g.AllowedURLChannels)
	aa, _ := json.Marshal(g.AllowedAttachChannels)
	aw, _ := json.Marshal(g.AllowedWebhooks)
	aiu, _ := json.Marshal(g.AllowedInviteUsers)
	an, _ := json.Marshal(g.AntiNukeWhitelist)

	var expPtr *time.Time
	if !g.LicenseExpiresAt.IsZero() {
		expPtr = &g.LicenseExpiresAt
	}

	_, _ = s.Pool.Exec(context.Background(), `
		INSERT INTO guild_configs (
			guild_id, prefix, password_hash, failed_attempts, plan_tier, license_expires_at, custom_ai_api_key,
			welcome_channel, welcome_message, welcome_image, welcome_dm,
			goodbye_channel, goodbye_message, invite_tracking_channel, drag_me_enabled, afk_channel, temp_vc_trigger, temp_vc_category,
			mention_dm, nick_prefix, nick_suffix, common_role, admin_approval_role,
			ban_log_channel, role_log_channel, vc_log_channel, msg_log_channel, server_log_channel, channel_status_channel, channel_status_msg_id, channel_status_interval,
			ticket_category, ticket_staff_role, ticket_one_per_user,
			sec_badwords, badwords_list, sec_badwords_ai, badwords_timeout_min, badwords_violation_at,
			sec_bot_protection, allowed_bots, bot_timeout_min, sec_url_protection, allowed_url_channels, url_timeout_min,
			sec_attachment_protection, allowed_attach_channels, attach_timeout_min, sec_spam_protection, spam_timeout_min,
			sec_webhook_protection, allowed_webhooks, webhook_timeout_min, sec_invite_protection, invite_edit_protection, official_invite, allowed_invite_users,
			sec_raid_protection, raid_join_threshold, raid_account_age_hr, sec_antinuke, antinuke_punishment, antinuke_whitelist,
			sec_hierarchy_shield, hierarchy_paused, daily_ban_limit, daily_kick_limit, daily_timeout_limit,
			sec_verification, verify_channel, verified_role, auto_verify_staff, ratelimit_mode, updated_at
		) VALUES (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,
			$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,$37,$38,$39,$40,$41,$42,
			$43,$44,$45,$46,$47,$48,$49,$50,$51,$52,$53,$54,$55,$56,$57,$58,$59,$60,$61,$62,
			$63,$64,$65,$66,$67,$68,$69,$70,$71,$72,$73,NOW()
		)
		ON CONFLICT (guild_id) DO UPDATE SET
			prefix=EXCLUDED.prefix, password_hash=EXCLUDED.password_hash, failed_attempts=EXCLUDED.failed_attempts,
			plan_tier=EXCLUDED.plan_tier, license_expires_at=EXCLUDED.license_expires_at, custom_ai_api_key=EXCLUDED.custom_ai_api_key,
			welcome_channel=EXCLUDED.welcome_channel, welcome_message=EXCLUDED.welcome_message, welcome_image=EXCLUDED.welcome_image, welcome_dm=EXCLUDED.welcome_dm,
			goodbye_channel=EXCLUDED.goodbye_channel, goodbye_message=EXCLUDED.goodbye_message, invite_tracking_channel=EXCLUDED.invite_tracking_channel,
			drag_me_enabled=EXCLUDED.drag_me_enabled, afk_channel=EXCLUDED.afk_channel,
			temp_vc_trigger=EXCLUDED.temp_vc_trigger, temp_vc_category=EXCLUDED.temp_vc_category, mention_dm=EXCLUDED.mention_dm,
			nick_prefix=EXCLUDED.nick_prefix, nick_suffix=EXCLUDED.nick_suffix, common_role=EXCLUDED.common_role, admin_approval_role=EXCLUDED.admin_approval_role,
			ban_log_channel=EXCLUDED.ban_log_channel, role_log_channel=EXCLUDED.role_log_channel, vc_log_channel=EXCLUDED.vc_log_channel,
			msg_log_channel=EXCLUDED.msg_log_channel, server_log_channel=EXCLUDED.server_log_channel,
			channel_status_channel=EXCLUDED.channel_status_channel, channel_status_msg_id=EXCLUDED.channel_status_msg_id, channel_status_interval=EXCLUDED.channel_status_interval,
			ticket_category=EXCLUDED.ticket_category, ticket_staff_role=EXCLUDED.ticket_staff_role, ticket_one_per_user=EXCLUDED.ticket_one_per_user,
			sec_badwords=EXCLUDED.sec_badwords, badwords_list=EXCLUDED.badwords_list, sec_badwords_ai=EXCLUDED.sec_badwords_ai,
			badwords_timeout_min=EXCLUDED.badwords_timeout_min, badwords_violation_at=EXCLUDED.badwords_violation_at,
			sec_bot_protection=EXCLUDED.sec_bot_protection, allowed_bots=EXCLUDED.allowed_bots, bot_timeout_min=EXCLUDED.bot_timeout_min,
			sec_url_protection=EXCLUDED.sec_url_protection, allowed_url_channels=EXCLUDED.allowed_url_channels, url_timeout_min=EXCLUDED.url_timeout_min,
			sec_attachment_protection=EXCLUDED.sec_attachment_protection, allowed_attach_channels=EXCLUDED.allowed_attach_channels, attach_timeout_min=EXCLUDED.attach_timeout_min,
			sec_spam_protection=EXCLUDED.sec_spam_protection, spam_timeout_min=EXCLUDED.spam_timeout_min,
			sec_webhook_protection=EXCLUDED.sec_webhook_protection, allowed_webhooks=EXCLUDED.allowed_webhooks, webhook_timeout_min=EXCLUDED.webhook_timeout_min,
			sec_invite_protection=EXCLUDED.sec_invite_protection, invite_edit_protection=EXCLUDED.invite_edit_protection, official_invite=EXCLUDED.official_invite, allowed_invite_users=EXCLUDED.allowed_invite_users,
			sec_raid_protection=EXCLUDED.sec_raid_protection, raid_join_threshold=EXCLUDED.raid_join_threshold, raid_account_age_hr=EXCLUDED.raid_account_age_hr,
			sec_antinuke=EXCLUDED.sec_antinuke, antinuke_punishment=EXCLUDED.antinuke_punishment, antinuke_whitelist=EXCLUDED.antinuke_whitelist,
			sec_hierarchy_shield=EXCLUDED.sec_hierarchy_shield, hierarchy_paused=EXCLUDED.hierarchy_paused,
			daily_ban_limit=EXCLUDED.daily_ban_limit, daily_kick_limit=EXCLUDED.daily_kick_limit, daily_timeout_limit=EXCLUDED.daily_timeout_limit,
			sec_verification=EXCLUDED.sec_verification, verify_channel=EXCLUDED.verify_channel, verified_role=EXCLUDED.verified_role, auto_verify_staff=EXCLUDED.auto_verify_staff,
			ratelimit_mode=EXCLUDED.ratelimit_mode, updated_at=NOW()
	`, g.GuildID, g.Prefix, g.PasswordHash, g.FailedAttempts, g.PlanTier, expPtr, g.CustomAIAPIKey,
		g.WelcomeChannel, g.WelcomeMessage, g.WelcomeImage, g.WelcomeDM,
		g.GoodbyeChannel, g.GoodbyeMessage, g.InviteTrackingChannel, g.DragMeEnabled, g.AFKChannel, g.TempVCTrigger, g.TempVCCategory,
		g.MentionDM, g.NickPrefix, g.NickSuffix, g.CommonRole, g.AdminApprovalRole,
		g.BanLogChannel, g.RoleLogChannel, g.VCLogChannel, g.MsgLogChannel, g.ServerLogChannel, g.ChannelStatusChannel, g.ChannelStatusMsgID, g.ChannelStatusInterval,
		g.TicketCategory, g.TicketStaffRole, g.TicketOnePerUser,
		g.SecBadWords, bw, g.SecBadWordsAI, g.BadWordsTimeoutMin, g.BadWordsViolationAt,
		g.SecBotProtection, ab, g.BotTimeoutMin, g.SecURLProtection, au, g.URLTimeoutMin,
		g.SecAttachmentProtection, aa, g.AttachTimeoutMin, g.SecSpamProtection, g.SpamTimeoutMin,
		g.SecWebhookProtection, aw, g.WebhookTimeoutMin, g.SecInviteProtection, g.InviteEditProtection, g.OfficialInvite, aiu,
		g.SecRaidProtection, g.RaidJoinThreshold, g.RaidAccountAgeHr, g.SecAntiNuke, g.AntiNukePunishment, an,
		g.SecHierarchyShield, g.HierarchyPaused, g.DailyBanLimit, g.DailyKickLimit, g.DailyTimeoutLimit,
		g.SecVerification, g.VerifyChannel, g.VerifiedRole, g.AutoVerifyStaff, g.RateLimitMode)
}

func (s *Store) GenerateLicenseKey(days int, plan string) string {
	plan = strings.ToLower(plan)
	if plan != "ai" {
		plan = "basic"
	}
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	code := strings.ToUpper(hex.EncodeToString(b))
	key := fmt.Sprintf("DW-%s-%dD-%s", strings.ToUpper(plan), days, code)

	rec := &LicenseRecord{Key: key, PlanType: plan, DurationDays: days}
	s.mu.Lock()
	s.LicenseCache[key] = rec
	s.mu.Unlock()

	if s.Pool != nil {
		_, _ = s.Pool.Exec(context.Background(), `INSERT INTO license_keys (license_key, plan_type, duration_days) VALUES ($1, $2, $3)`, key, plan, days)
	}
	return key
}

func (s *Store) RedeemLicense(key, guildID, userID, apiKey string) (string, error) {
	key = strings.ToUpper(strings.TrimSpace(key))
	s.mu.Lock()
	rec, ok := s.LicenseCache[key]
	s.mu.Unlock()

	if !ok && s.Pool != nil {
		var r LicenseRecord
		err := s.Pool.QueryRow(context.Background(), `SELECT license_key, plan_type, duration_days, redeemed_guild_id, revoked FROM license_keys WHERE license_key=$1`, key).Scan(&r.Key, &r.PlanType, &r.DurationDays, &r.RedeemedGuildID, &r.Revoked)
		if err == nil {
			rec = &r
			ok = true
		}
	}

	if !ok {
		return "", fmt.Errorf("invalid license key")
	}
	if rec.Revoked {
		return "", fmt.Errorf("this license key has been revoked by Developer Error")
	}
	if rec.RedeemedGuildID != "" && rec.RedeemedGuildID != guildID {
		return "", fmt.Errorf("this license key is already bound to another server")
	}

	exp := time.Now().Add(time.Duration(rec.DurationDays) * 24 * time.Hour)
	rec.RedeemedGuildID = guildID
	rec.RedeemedBy = userID
	rec.ExpiresAt = exp

	s.mu.Lock()
	s.LicenseCache[key] = rec
	s.mu.Unlock()

	if s.Pool != nil {
		_, _ = s.Pool.Exec(context.Background(), `UPDATE license_keys SET redeemed_guild_id=$1, redeemed_by=$2, redeemed_at=NOW(), expires_at=$3 WHERE license_key=$4`, guildID, userID, exp, key)
	}

	g := s.GetGuild(guildID)
	g.PlanTier = rec.PlanType
	g.LicenseExpiresAt = exp
	if apiKey != "" {
		g.CustomAIAPIKey = strings.TrimSpace(apiKey)
	}
	s.SaveGuild(g)
	return rec.PlanType, nil
}

func (s *Store) IsGuildLicensed(guildID, guildOwnerID, botOwnerID string) (bool, string) {
	if guildOwnerID == botOwnerID {
		return true, "owner"
	}
	g := s.GetGuild(guildID)
	if g.PlanTier == "owner" {
		return true, "owner"
	}
	if g.PlanTier == "locked" || g.PlanTier == "" {
		return false, "locked"
	}
	if !g.LicenseExpiresAt.IsZero() && time.Now().After(g.LicenseExpiresAt) {
		g.PlanTier = "locked"
		s.SaveGuild(g)
		return false, "expired"
	}
	return true, g.PlanTier
}

func (s *Store) IsUnlocked(guildID, userID, ownerID string) bool {
	if userID == ownerID {
		return true
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	exp, ok := s.UnlockedSes[guildID+":"+userID]
	return ok && time.Now().Before(exp)
}

func (s *Store) GrantUnlock(guildID, userID string, duration time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.UnlockedSes[guildID+":"+userID] = time.Now().Add(duration)
}

func (s *Store) EnsureSchema() {
	if s.Pool == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	stmts := []string{
		`ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS channel_status_channel TEXT DEFAULT ''`,
		`ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS channel_status_msg_id TEXT DEFAULT ''`,
		`ALTER TABLE guild_configs ADD COLUMN IF NOT EXISTS channel_status_interval INT DEFAULT 60`,
		`ALTER TABLE bot_global_config ADD COLUMN IF NOT EXISTS announced_guilds JSONB DEFAULT '[]'::jsonb`,
		`ALTER TABLE bot_global_config ADD COLUMN IF NOT EXISTS status_presence TEXT DEFAULT 'dnd'`,
	}
	for _, q := range stmts {
		if _, err := s.Pool.Exec(ctx, q); err != nil {
			log.Printf("[DB MIGRATE WARNING] %v", err)
		}
	}
}
