package security

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strings"
	"sync"
	"time"

	"darkwall-security-bot/internal/database"
	"darkwall-security-bot/internal/ui"

	"github.com/bwmarrin/discordgo"
)

type Engine struct {
	Store        *database.Store
	OwnerID      string
	ManagedAIKey string
	mu           sync.Mutex
	nukeTracker  map[string][]time.Time
	msgTimes     map[string][]time.Time
	joinTracker  map[string][]time.Time
	badWordWarns map[string]int
	userWarns    map[string]int
	modDaily     map[string]int
	tempVCs      map[string]bool
	openTickets  map[string]string
}

func NewEngine(store *database.Store, ownerID, managedAIKey string) *Engine {
	return &Engine{
		Store:        store,
		OwnerID:      ownerID,
		ManagedAIKey: managedAIKey,
		nukeTracker:  make(map[string][]time.Time),
		msgTimes:     make(map[string][]time.Time),
		joinTracker:  make(map[string][]time.Time),
		badWordWarns: make(map[string]int),
		userWarns:    make(map[string]int),
		modDaily:     make(map[string]int),
		tempVCs:      make(map[string]bool),
		openTickets:  make(map[string]string),
	}
}

func (e *Engine) AddWarning(guildID, userID, reason string) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.userWarns[guildID+":"+userID]++
	return e.userWarns[guildID+":"+userID]
}

func (e *Engine) ClearWarnings(guildID, userID string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.userWarns, guildID+":"+userID)
}

func (e *Engine) GetOpenTicket(guildID, userID string) string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.openTickets[guildID+":"+userID]
}

func (e *Engine) SetOpenTicket(guildID, userID, channelID string) {
	e.mu.Lock()
	e.openTickets[guildID+":"+userID] = channelID
	e.mu.Unlock()
}

func (e *Engine) ClearTicketByChannel(channelID string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for k, ch := range e.openTickets {
		if ch == channelID {
			delete(e.openTickets, k)
		}
	}
}

func (e *Engine) isWhitelisted(g *database.GuildConfig, userID, botSelfID string) bool {
	if userID == e.OwnerID || userID == botSelfID {
		return true
	}
	for _, id := range g.AntiNukeWhitelist {
		if id == userID {
			return true
		}
	}
	return false
}

func (e *Engine) TrackNukeAction(s *discordgo.Session, guildID, executorID, actionName string, undoFunc func()) {
	guild, err := s.State.Guild(guildID)
	guildOwner := ""
	if err == nil {
		guildOwner = guild.OwnerID
	}
	if licensed, _ := e.Store.IsGuildLicensed(guildID, guildOwner, e.OwnerID); !licensed {
		return
	}

	g := e.Store.GetGuild(guildID)
	if !g.SecAntiNuke {
		return
	}
	if executorID == "" || executorID == guildOwner || e.isWhitelisted(g, executorID, s.State.User.ID) {
		return
	}

	key := guildID + ":" + executorID
	now := time.Now()

	e.mu.Lock()
	list := e.nukeTracker[key]
	var valid []time.Time
	for _, t := range list {
		if now.Sub(t) <= 10*time.Second {
			valid = append(valid, t)
		}
	}
	valid = append(valid, now)
	e.nukeTracker[key] = valid
	count := len(valid)
	e.mu.Unlock()

	if count >= 2 {
		log.Printf("[SENTINEL ANTI-NUKE] Neutralizing %s in guild %s (%s)", executorID, guildID, actionName)
		if g.AntiNukePunishment == "kick" {
			_ = s.GuildMemberDeleteWithReason(guildID, executorID, "DARKWALL Sentinel Anti-Nuke: "+actionName)
		} else {
			_ = s.GuildBanCreateWithReason(guildID, executorID, "DARKWALL Sentinel Anti-Nuke: "+actionName, 1)
		}
		if undoFunc != nil {
			go undoFunc()
		}
		desc := fmt.Sprintf("**Attacker:** <@%s> (`%s`)\n**Trigger Action:** `%s`\n**Response:** Instant `%s` + Auto-Recovery Executed",
			executorID, executorID, actionName, strings.ToUpper(g.AntiNukePunishment))
		e.LogSecurityEvent(s, g, ui.E("dw_shield")+" SENTINEL ANTI-NUKE TRIGGERED", desc, ui.ColorAlertRed)
	}
}

func (e *Engine) LogSecurityEvent(s *discordgo.Session, g *database.GuildConfig, title, desc string, color int) {
	if g.ServerLogChannel == "" {
		return
	}
	_, _ = ui.SendV2ChannelMessage(s.Token, g.ServerLogChannel, ui.BuildStatusCardV2(title, desc, color))
}

func (e *Engine) CheckHierarchyLimit(s *discordgo.Session, guildID, modID, action string) (bool, string) {
	if modID == e.OwnerID {
		return true, ""
	}
	guild, err := s.State.Guild(guildID)
	if err == nil && guild.OwnerID == modID {
		return true, ""
	}

	g := e.Store.GetGuild(guildID)
	if !g.SecHierarchyShield {
		return true, ""
	}

	limit := g.DailyBanLimit
	if action == "kick" {
		limit = g.DailyKickLimit
	} else if action == "timeout" {
		limit = g.DailyTimeoutLimit
	}

	day := time.Now().Format("2006-01-02")
	key := fmt.Sprintf("%s:%s:%s:%s", guildID, modID, day, action)

	e.mu.Lock()
	current := e.modDaily[key]
	if current >= limit {
		e.mu.Unlock()
		if guild != nil {
			if dm, err := s.UserChannelCreate(guild.OwnerID); err == nil {
				_, _ = ui.SendV2ChannelMessage(s.Token, dm.ID, ui.BuildStatusCardV2(
					ui.E("dw_clock")+" Hierarchy Shield — Daily Limit Reached",
					fmt.Sprintf("Moderator <@%s> hit their daily `%s` cap (`%d/%d`) in **%s**.", modID, action, current, limit, guild.Name),
					ui.ColorGraphite,
				))
			}
		}
		return false, fmt.Sprintf("%s **Hierarchy Shield:** Daily `%s` limit (`%d/%d`) reached. Server Owner notified.", ui.E("dw_shield"), action, current, limit)
	}
	e.modDaily[key] = current + 1
	e.mu.Unlock()
	return true, ""
}

var (
	urlRegex        = regexp.MustCompile(`(?i)(https?://|www\.)[^\s]+`)
	inviteRegex     = regexp.MustCompile(`(?i)(discord\.gg/|discord\.com/invite/|discordapp\.com/invite/)[^\s]+`)
	suspiciousRegex = regexp.MustCompile(`[*@$!134570_]`)
)

func normalizeObfuscatedText(input string) string {
	replacer := strings.NewReplacer(
		"@", "a", "4", "a", "3", "e", "1", "i", "!", "i",
		"0", "o", "$", "s", "5", "s", "7", "t",
		"*", "", ".", "", "-", "", "_", "", " ", "",
	)
	return replacer.Replace(strings.ToLower(input))
}

func (e *Engine) applyBadWordPenalty(s *discordgo.Session, g *database.GuildConfig, m *discordgo.MessageCreate, reason string) {
	_ = s.ChannelMessageDelete(m.ChannelID, m.ID)
	threshold := g.BadWordsViolationAt
	if threshold < 1 {
		threshold = 1
	}
	key := m.GuildID + ":" + m.Author.ID
	e.mu.Lock()
	e.badWordWarns[key]++
	warns := e.badWordWarns[key]
	if warns >= threshold {
		e.badWordWarns[key] = 0
	}
	e.mu.Unlock()

	if warns >= threshold {
		until := time.Now().Add(time.Duration(g.BadWordsTimeoutMin) * time.Minute)
		_ = s.GuildMemberTimeout(m.GuildID, m.Author.ID, &until)
		e.LogSecurityEvent(s, g, ui.E("dw_block")+" "+reason, fmt.Sprintf("Timed out <@%s> for `%dm` (`%d/%d` violations).", m.Author.ID, g.BadWordsTimeoutMin, warns, threshold), ui.ColorGraphite)
	} else {
		e.LogSecurityEvent(s, g, ui.E("dw_block")+" "+reason+" (Warning)", fmt.Sprintf("Deleted message from <@%s> (`%d/%d` warnings).", m.Author.ID, warns, threshold), ui.ColorGraphite)
	}
}

func (e *Engine) InspectMessage(s *discordgo.Session, m *discordgo.MessageCreate) bool {
	if m.Author == nil || m.Author.Bot || m.GuildID == "" || m.Author.ID == e.OwnerID {
		return false
	}

	guild, _ := s.State.Guild(m.GuildID)
	guildOwner := ""
	if guild != nil {
		guildOwner = guild.OwnerID
		if guildOwner == m.Author.ID {
			return false
		}
	}

	licensed, tier := e.Store.IsGuildLicensed(m.GuildID, guildOwner, e.OwnerID)
	if !licensed {
		return false
	}

	g := e.Store.GetGuild(m.GuildID)

	if g.SecInviteProtection && inviteRegex.MatchString(m.Content) && !contains(g.AllowedInviteUsers, m.Author.ID) {
		_ = s.ChannelMessageDelete(m.ChannelID, m.ID)
		_ = s.GuildMemberDeleteWithReason(m.GuildID, m.Author.ID, "DARKWALL Invite Protection")
		if g.OfficialInvite != "" {
			if dm, err := s.UserChannelCreate(m.Author.ID); err == nil {
				_, _ = s.ChannelMessageSend(dm.ID, ui.E("dw_block")+" Unauthorized invite links are blocked. Official server invite: "+g.OfficialInvite)
			}
		}
		return true
	}

	if g.SecURLProtection && urlRegex.MatchString(m.Content) && !contains(g.AllowedURLChannels, m.ChannelID) {
		_ = s.ChannelMessageDelete(m.ChannelID, m.ID)
		until := time.Now().Add(time.Duration(g.URLTimeoutMin) * time.Minute)
		_ = s.GuildMemberTimeout(m.GuildID, m.Author.ID, &until)
		return true
	}

	if g.SecAttachmentProtection && len(m.Attachments) > 0 && !contains(g.AllowedAttachChannels, m.ChannelID) {
		_ = s.ChannelMessageDelete(m.ChannelID, m.ID)
		until := time.Now().Add(time.Duration(g.AttachTimeoutMin) * time.Minute)
		_ = s.GuildMemberTimeout(m.GuildID, m.Author.ID, &until)
		return true
	}

	if g.SecBadWords {
		lower := strings.ToLower(m.Content)
		normalized := normalizeObfuscatedText(m.Content)
		for _, bad := range g.BadWordsList {
			b := strings.ToLower(strings.TrimSpace(bad))
			if b == "" {
				continue
			}
			if strings.Contains(lower, b) || strings.Contains(normalized, normalizeObfuscatedText(b)) {
				e.applyBadWordPenalty(s, g, m, "Bad Words Protection")
				return true
			}
		}

		if g.SecBadWordsAI && (tier == "owner" || tier == "ai" || tier == "friend") && suspiciousRegex.MatchString(m.Content) {
			activeKey := g.CustomAIAPIKey
			if tier == "owner" && activeKey == "" {
				activeKey = e.ManagedAIKey
			}
			if activeKey != "" && CheckAIModeration(activeKey, m.Content) {
				e.applyBadWordPenalty(s, g, m, "AI Abuse Filter")
				return true
			}
		}
	}

	if g.SecSpamProtection {
		key := m.GuildID + ":" + m.Author.ID
		now := time.Now()
		e.mu.Lock()
		var recent []time.Time
		for _, t := range e.msgTimes[key] {
			if now.Sub(t) <= 3*time.Second {
				recent = append(recent, t)
			}
		}
		recent = append(recent, now)
		e.msgTimes[key] = recent
		e.mu.Unlock()

		if len(recent) >= 3 {
			_ = s.ChannelMessageDelete(m.ChannelID, m.ID)
			until := time.Now().Add(time.Duration(g.SpamTimeoutMin) * time.Minute)
			_ = s.GuildMemberTimeout(m.GuildID, m.Author.ID, &until)
			e.LogSecurityEvent(s, g, ui.E("dw_shield")+" Anti-Spam Triggered", fmt.Sprintf("Timed out <@%s> for rapid message burst.", m.Author.ID), ui.ColorGraphite)
			return true
		}
	}

	return false
}

func (e *Engine) InspectMemberJoin(s *discordgo.Session, m *discordgo.GuildMemberAdd) {
	guild, _ := s.State.Guild(m.GuildID)
	guildOwner := ""
	if guild != nil {
		guildOwner = guild.OwnerID
	}
	if licensed, _ := e.Store.IsGuildLicensed(m.GuildID, guildOwner, e.OwnerID); !licensed {
		return
	}

	g := e.Store.GetGuild(m.GuildID)

	if m.User.Bot && g.SecBotProtection {
		if !contains(g.AllowedBots, m.User.ID) && m.User.ID != s.State.User.ID {
			_ = s.GuildMemberDeleteWithReason(m.GuildID, m.User.ID, "DARKWALL Bot Protection")
			if logs, err := s.GuildAuditLog(m.GuildID, "", "", int(discordgo.AuditLogActionBotAdd), 1); err == nil && len(logs.AuditLogEntries) > 0 {
				adderID := logs.AuditLogEntries[0].UserID
				if adderID != e.OwnerID {
					until := time.Now().Add(time.Duration(g.BotTimeoutMin) * time.Minute)
					_ = s.GuildMemberTimeout(m.GuildID, adderID, &until)
				}
			}
			e.LogSecurityEvent(s, g, ui.E("dw_bot")+" Unauthorized Bot Kicked", fmt.Sprintf("Bot **%s** (`%s`) blocked and kicked.", m.User.Username, m.User.ID), ui.ColorAlertRed)
			return
		}
	}

	if g.SecRaidProtection && !m.User.Bot {
		now := time.Now()
		e.mu.Lock()
		var joins []time.Time
		for _, t := range e.joinTracker[m.GuildID] {
			if now.Sub(t) <= 60*time.Second {
				joins = append(joins, t)
			}
		}
		joins = append(joins, now)
		e.joinTracker[m.GuildID] = joins
		joinRate := len(joins)
		e.mu.Unlock()

		createdAt, _ := discordgo.SnowflakeTimestamp(m.User.ID)
		isBrandNew := time.Since(createdAt) < time.Duration(g.RaidAccountAgeHr)*time.Hour

		if joinRate >= g.RaidJoinThreshold || isBrandNew {
			_ = s.GuildMemberMute(m.GuildID, m.User.ID, true)
			if dm, err := s.UserChannelCreate(m.User.ID); err == nil {
				_, _ = ui.SendV2ChannelMessage(s.Token, dm.ID, []interface{}{
					ui.Container(ui.ColorGraphite,
						ui.Text(ui.HeaderLine("ANTI-RAID")),
						ui.Text(fmt.Sprintf("## %s DARKWALL Anti-Raid Quarantine\nUnusual join activity detected. Click below to prove you are human and unmute yourself.", ui.E("dw_shield"))),
						ui.Row(ui.Btn("Are you human? Verify", "raid_verify_"+m.GuildID, ui.BtnSuccess, "dw_shield")),
					),
				})
			}
		}
	}

	if g.CommonRole != "" && !m.User.Bot {
		_ = s.GuildMemberRoleAdd(m.GuildID, m.User.ID, g.CommonRole)
	}
	if (g.NickPrefix != "" || g.NickSuffix != "") && !m.User.Bot {
		newNick := strings.TrimSpace(fmt.Sprintf("%s %s %s", g.NickPrefix, m.User.Username, g.NickSuffix))
		if len(newNick) <= 32 {
			_ = s.GuildMemberNickname(m.GuildID, m.User.ID, newNick)
		}
	}

	if g.WelcomeChannel != "" {
		msgText := strings.ReplaceAll(g.WelcomeMessage, "{member}", fmt.Sprintf("<@%s>", m.User.ID))
		_, _ = ui.SendV2ChannelMessage(s.Token, g.WelcomeChannel, ui.BuildStatusCardV2(ui.E("dw_dot")+" Welcome!", msgText, ui.ColorGraphite))
	}

	if g.InviteTrackingChannel != "" {
		created, _ := discordgo.SnowflakeTimestamp(m.User.ID)
		desc := fmt.Sprintf("**Member:** <@%s> (`%s`)\n**Account Created:** <t:%d:R>", m.User.ID, m.User.ID, created.Unix())
		_, _ = ui.SendV2ChannelMessage(s.Token, g.InviteTrackingChannel, ui.BuildStatusCardV2(ui.E("dw_link")+" Member Joined", desc, ui.ColorGraphite))
	}
}

func (e *Engine) CreateBackup(s *discordgo.Session, guildID string, slot int, name string) error {
	if e.Store.Pool == nil {
		return fmt.Errorf("database not connected")
	}
	guild, err := s.Guild(guildID)
	if err != nil {
		return err
	}
	channels, _ := s.GuildChannels(guildID)
	snapshot := map[string]interface{}{"name": guild.Name, "roles": guild.Roles, "channels": channels}
	raw, _ := json.Marshal(snapshot)
	_, err = e.Store.Pool.Exec(context.Background(), `
		INSERT INTO guild_backups (guild_id, slot, backup_name, snapshot, created_at)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (guild_id, slot) DO UPDATE SET backup_name=EXCLUDED.backup_name, snapshot=EXCLUDED.snapshot, created_at=NOW()
	`, guildID, slot, name, raw)
	return err
}

func (e *Engine) TrackTempVC(chID string) {
	e.mu.Lock()
	e.tempVCs[chID] = true
	e.mu.Unlock()
}

func (e *Engine) IsTempVC(chID string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.tempVCs[chID]
}

func (e *Engine) UntrackTempVC(chID string) {
	e.mu.Lock()
	delete(e.tempVCs, chID)
	e.mu.Unlock()
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
