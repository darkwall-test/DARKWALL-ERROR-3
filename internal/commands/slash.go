package commands

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"darkwall-security-bot/internal/config"
	"darkwall-security-bot/internal/database"
	"darkwall-security-bot/internal/security"
	"darkwall-security-bot/internal/ui"

	"github.com/bwmarrin/discordgo"
	"golang.org/x/crypto/bcrypt"
)

type RawInteraction struct {
	ID        string `json:"id"`
	Type      int    `json:"type"`
	Token     string `json:"token"`
	GuildID   string `json:"guild_id"`
	ChannelID string `json:"channel_id"`
	Member    *struct {
		User *discordgo.User `json:"user"`
	} `json:"member"`
	User    *discordgo.User `json:"user"`
	Message *struct {
		ID string `json:"id"`
	} `json:"message"`
	Data struct {
		Name          string   `json:"name"`
		CustomID      string   `json:"custom_id"`
		ComponentType int      `json:"component_type"`
		Values        []string `json:"values"`
		Options       []struct {
			Name  string          `json:"name"`
			Type  int             `json:"type"`
			Value json.RawMessage `json:"value"`
		} `json:"options"`
		Components []struct {
			Type       int `json:"type"`
			Components []struct {
				Type     int    `json:"type"`
				CustomID string `json:"custom_id"`
				Value    string `json:"value"`
			} `json:"components"`
		} `json:"components"`
	} `json:"data"`
}

func (r *RawInteraction) UserID() string {
	if r.Member != nil && r.Member.User != nil {
		return r.Member.User.ID
	}
	if r.User != nil {
		return r.User.ID
	}
	return ""
}

func (r *RawInteraction) OptionString(name string) string {
	for _, opt := range r.Data.Options {
		if opt.Name == name {
			var s string
			if json.Unmarshal(opt.Value, &s) == nil {
				return s
			}
		}
	}
	return ""
}

func (r *RawInteraction) OptionInt(name string) int {
	for _, opt := range r.Data.Options {
		if opt.Name == name {
			var n int
			if json.Unmarshal(opt.Value, &n) == nil {
				return n
			}
		}
	}
	return 0
}

func (r *RawInteraction) ModalValues() []string {
	var out []string
	for _, row := range r.Data.Components {
		for _, comp := range row.Components {
			out = append(out, comp.Value)
		}
	}
	return out
}

func SlashDefinitions() []*discordgo.ApplicationCommand {
	adminPerm := int64(discordgo.PermissionAdministrator)
	modPerm := int64(discordgo.PermissionModerateMembers)

	return []*discordgo.ApplicationCommand{
		{Name: "plans", Description: "View DARKWALL BOT ONLY & BOT + AI pricing and payment details"},
		{Name: "dashboard", Description: "Open DARKWALL Web Control Dashboard"},
		{
			Name:                     "channel_status",
			Description:              "Configure or post a live auto-updating Server & Security Status board in a channel",
			DefaultMemberPermissions: &adminPerm,
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "action",
					Description: "Action to perform",
					Required:    true,
					Choices: []*discordgo.ApplicationCommandOptionChoice{
						{Name: "Set Current Channel (Live Auto-Update)", Value: "set"},
						{Name: "Refresh Now", Value: "refresh"},
						{Name: "Disable Live Status Board", Value: "off"},
					},
				},
			},
		},
		{
			Name:                     "redeem",
			Description:              "Activate DARKWALL on this server with a commercial license key",
			DefaultMemberPermissions: &adminPerm,
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: "key", Description: "Your DARKWALL License Key", Required: true},
				{Type: discordgo.ApplicationCommandOptionString, Name: "apikey", Description: "Optional Groq/Gemini API Key", Required: false},
			},
		},
		{
			Name:                     "setapikey",
			Description:              "Set or update Groq/Gemini API key for AI Abuse Moderation",
			DefaultMemberPermissions: &adminPerm,
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: "apikey", Description: "Groq (gsk_...) or Gemini (AIza...) API Key", Required: true},
			},
		},
		{
			Name:                     "createpassword",
			Description:              "Create or update the sealed bcrypt password for DARKWALL settings",
			DefaultMemberPermissions: &adminPerm,
		},
		{
			Name:                     "reset",
			Description:              "Reset server password and DARKWALL settings (Server Owner only)",
			DefaultMemberPermissions: &adminPerm,
		},
		{
			Name:                     "security",
			Description:              "Open Obsidian Aegis • Security Center (11 Protections + 46 Anti-Nuke Modules)",
			DefaultMemberPermissions: &adminPerm,
		},
		{
			Name:        "security_status",
			Description: "View live armed security shields and active plan status",
		},
		{
			Name:                     "setup",
			Description:              "Open Server Setup (Welcome, Goodbye, Invite Tracking, AFK, Temp VCs, Logs & Tickets)",
			DefaultMemberPermissions: &adminPerm,
		},
		{
			Name:                     "ban",
			Description:              "Ban a member (Protected by Hierarchy Shield)",
			DefaultMemberPermissions: &modPerm,
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member to ban", Required: true},
				{Type: discordgo.ApplicationCommandOptionString, Name: "reason", Description: "Reason for ban", Required: false},
			},
		},
		{
			Name:                     "unban",
			Description:              "Unban a user ID from this server",
			DefaultMemberPermissions: &modPerm,
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: "userid", Description: "User ID to unban", Required: true},
				{Type: discordgo.ApplicationCommandOptionString, Name: "reason", Description: "Reason for unban", Required: false},
			},
		},
		{
			Name:                     "kick",
			Description:              "Kick a member (Protected by Hierarchy Shield)",
			DefaultMemberPermissions: &modPerm,
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member to kick", Required: true},
				{Type: discordgo.ApplicationCommandOptionString, Name: "reason", Description: "Reason for kick", Required: false},
			},
		},
		{
			Name:                     "timeout",
			Description:              "Timeout a member (Protected by Hierarchy Shield)",
			DefaultMemberPermissions: &modPerm,
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member to timeout", Required: true},
				{Type: discordgo.ApplicationCommandOptionInteger, Name: "minutes", Description: "Duration in minutes", Required: true},
				{Type: discordgo.ApplicationCommandOptionString, Name: "reason", Description: "Reason", Required: false},
			},
		},
		{
			Name:                     "untimeout",
			Description:              "Remove timeout from a member",
			DefaultMemberPermissions: &modPerm,
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member to untimeout", Required: true},
			},
		},
		{
			Name:                     "warn",
			Description:              "Issue a warning to a member",
			DefaultMemberPermissions: &modPerm,
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member to warn", Required: true},
				{Type: discordgo.ApplicationCommandOptionString, Name: "reason", Description: "Warning reason", Required: false},
			},
		},
		{
			Name:                     "clearwarning",
			Description:              "Clear warnings for a member",
			DefaultMemberPermissions: &modPerm,
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member to clear warnings for", Required: true},
			},
		},
	}
}

func HandleRawInteraction(s *discordgo.Session, raw json.RawMessage, store *database.Store, sec *security.Engine, cfg *config.Config) {
	var i RawInteraction
	if err := json.Unmarshal(raw, &i); err != nil {
		return
	}

	switch i.Type {
	case 2:
		handleSlashCommand(s, &i, store, sec, cfg)
	case 3:
		handleComponent(s, &i, store, sec, cfg)
	case 5:
		handleModalSubmit(s, &i, store, sec, cfg)
	}
}

func isServerOwnerOnly(s *discordgo.Session, i *RawInteraction, cfg *config.Config) bool {
	if i.GuildID == "" {
		return false
	}
	if guild, err := s.State.Guild(i.GuildID); err == nil {
		return i.UserID() == guild.OwnerID && i.UserID() != cfg.BotOwnerID
	}
	return false
}

func respondV2(s *discordgo.Session, i *RawInteraction, cfg *config.Config, isUpdate bool, ephemeral bool, comps []interface{}) {
	ownerScoped := isServerOwnerOnly(s, i, cfg)
	if ownerScoped {
		ephemeral = true
	}
	if i.Type == 3 {
		_ = ui.EditInteractionResponse(s.State.User.ID, i.Token, comps)
	} else {
		respType := 4
		if isUpdate {
			respType = 7
		}
		_ = ui.SendV2Interaction(i.ID, i.Token, respType, ephemeral, comps)
	}

	if ownerScoped && !isUpdate {
		go func(appID, tok string) {
			time.Sleep(5 * time.Minute)
			_ = ui.DeleteInteractionResponse(appID, tok)
		}(s.State.User.ID, i.Token)
	}
}

func respondModal(i *RawInteraction, customID, title string, inputs []discordgo.TextInput) {
	var rows []discordgo.MessageComponent
	for _, inp := range inputs {
		rows = append(rows, discordgo.ActionsRow{Components: []discordgo.MessageComponent{inp}})
	}
	_ = ui.SendV2InteractionModal(i.ID, i.Token, customID, title, rows)
}

func handleSlashCommand(s *discordgo.Session, i *RawInteraction, store *database.Store, sec *security.Engine, cfg *config.Config) {
	userID := i.UserID()
	cmdName := i.Data.Name

	if cmdName == "plans" {
		respondV2(s, i, cfg, false, true, ui.BuildPlansV2(cfg.PlanBasicPrice, cfg.PlanAIPrice, cfg.PaymentUPI, cfg.PaymentPayPal, cfg.BotOwnerID, cfg.DashboardURL))
		return
	}

	if cmdName == "dashboard" {
		if strings.TrimSpace(cfg.DashboardURL) != "" {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_crown")+" DARKWALL Web Dashboard", fmt.Sprintf("Open your control panel here: [Launch Dashboard](%s)", cfg.DashboardURL), ui.ColorGraphite))
		} else {
			respondV2(s, i, cfg, false, true, ui.BuildDashboardComingSoonV2(cfg.BotOwnerID))
		}
		return
	}

	if i.GuildID == "" {
		respondV2(s, i, cfg, false, true, ui.BuildCustomerDMV2(cfg.PlanBasicPrice, cfg.PlanAIPrice, cfg.PaymentUPI, cfg.PaymentPayPal, cfg.BotOwnerID, cfg.DashboardURL))
		return
	}

	if cmdName == "redeem" {
		key := i.OptionString("key")
		apiKey := i.OptionString("apikey")
		plan, err := store.RedeemLicense(key, i.GuildID, userID, apiKey)
		if err != nil {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" License Activation Failed", err.Error(), ui.ColorAlertRed))
			return
		}
		planTitle := "BOT ONLY"
		if plan == "ai" {
			planTitle = "BOT + AI"
		}
		desc := fmt.Sprintf("**Plan Unlocked:** `%s`\n\nNext step: Run `/createpassword` to seal your server settings, then `/security` to arm your shields!", planTitle)
		respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_shield")+" DARKWALL Activated!", desc, ui.ColorEmerald))
		return
	}

	guild, _ := s.State.Guild(i.GuildID)
	guildName := "This Server"
	guildOwner := ""
	if guild != nil {
		guildName = guild.Name
		guildOwner = guild.OwnerID
	}
	licensed, planTier := store.IsGuildLicensed(i.GuildID, guildOwner, cfg.BotOwnerID)
	if !licensed {
		respondV2(s, i, cfg, false, true, ui.BuildLockedV2(guildName, cfg.BotOwnerID, store.Global.SupportInvite, cfg.DashboardURL))
		return
	}

	switch cmdName {
	case "setapikey":
		if planTier == "basic" {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_ai")+" AI Mode Locked (Paid Feature)", "Your server is on the **BOT ONLY** plan. Contact Developer **Error** to upgrade to **BOT + AI**.", ui.ColorGraphite))
			return
		}
		g := store.GetGuild(i.GuildID)
		g.CustomAIAPIKey = strings.TrimSpace(i.OptionString("apikey"))
		store.SaveGuild(g)
		respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_ai")+" AI API Key Saved", "Your dedicated Groq/Gemini API key is now active.", ui.ColorEmerald))

	case "reset":
		if userID != guildOwner && userID != cfg.BotOwnerID {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" Owner Only", "Only the Server Owner can run `/reset`.", ui.ColorAlertRed))
			return
		}
		g := store.GetGuild(i.GuildID)
		g.PasswordHash = ""
		g.FailedAttempts = 0
		store.SaveGuild(g)
		respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_shield")+" Server Password Reset", "Server password cleared. Run `/createpassword` to set a new sealed password.", ui.ColorEmerald))

	case "createpassword":
		respondModal(i, "modal_create_password", "DARKWALL • Create Security Password", []discordgo.TextInput{
			{CustomID: "pw_new", Label: "New Password", Placeholder: "Enter a secure password", Style: discordgo.TextInputShort, MinLength: 4, MaxLength: 100, Required: true},
			{CustomID: "pw_confirm", Label: "Confirm Password", Placeholder: "Re-enter the password", Style: discordgo.TextInputShort, MinLength: 4, MaxLength: 100, Required: true},
		})

	case "security":
		g := store.GetGuild(i.GuildID)
		if g.PasswordHash == "" && userID != cfg.BotOwnerID {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" No Password Set", "You haven't set a password yet. Please use `/createpassword` to create one first.", ui.ColorGraphite))
			return
		}
		if !store.IsUnlocked(i.GuildID, userID, cfg.BotOwnerID) {
			promptUnlockModal(i, "security")
			return
		}
		respondV2(s, i, cfg, false, true, ui.BuildSecurityCenterV2(g, planTier, cfg.DashboardURL))

	case "setup":
		g := store.GetGuild(i.GuildID)
		if g.PasswordHash == "" && userID != cfg.BotOwnerID {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" No Password Set", "You haven't set a password yet. Please use `/createpassword` to create one first.", ui.ColorGraphite))
			return
		}
		if !store.IsUnlocked(i.GuildID, userID, cfg.BotOwnerID) {
			promptUnlockModal(i, "setup")
			return
		}
		respondV2(s, i, cfg, false, true, ui.BuildSetupV2(g, cfg.DashboardURL))

	case "channel_status":
		g := store.GetGuild(i.GuildID)
		action := strings.ToLower(i.OptionString("action"))
		switch action {
		case "off":
			if g.ChannelStatusChannel != "" && g.ChannelStatusMsgID != "" {
				_ = s.ChannelMessageDelete(g.ChannelStatusChannel, g.ChannelStatusMsgID)
			}
			g.ChannelStatusChannel = ""
			g.ChannelStatusMsgID = ""
			store.SaveGuild(g)
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_off")+" Live Channel Status Disabled", "Stopped auto-updating server status board.", ui.ColorGraphite))
		case "refresh", "set":
			targetCh := i.ChannelID
			if action == "refresh" && g.ChannelStatusChannel != "" {
				targetCh = g.ChannelStatusChannel
			}
			board := BuildGuildStatusBoard(s, g, planTier)
			if action == "refresh" && g.ChannelStatusMsgID != "" {
				if err := ui.EditV2ChannelMessage(s.Token, targetCh, g.ChannelStatusMsgID, board); err == nil {
					respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_check")+" Status Board Refreshed", fmt.Sprintf("Updated live telemetry in <#%s>.", targetCh), ui.ColorEmerald))
					return
				}
			}
			msgID, err := ui.SendV2ChannelMessage(s.Token, targetCh, board)
			if err != nil {
				respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" Error", err.Error(), ui.ColorAlertRed))
				return
			}
			g.ChannelStatusChannel = targetCh
			g.ChannelStatusMsgID = msgID
			store.SaveGuild(g)
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_check")+" Live Channel Status Active", fmt.Sprintf("Live server & security status board posted in <#%s> and will auto-update every `%ds`.", targetCh, g.ChannelStatusInterval), ui.ColorEmerald))
		}

	case "security_status":
		g := store.GetGuild(i.GuildID)
		st := func(on bool) string {
			if on {
				return ui.E("dw_dot") + " **Enabled**"
			}
			return ui.E("dw_off") + " Disabled"
		}
		desc := fmt.Sprintf("Current status of all security features:\n\n"+
			"%s **Bad Words Protection:** %s (%d words)\n"+
			"%s **Bot Protection:** %s (%d allowed)\n"+
			"%s **URL Protection:** %s (%d channels)\n"+
			"%s **Attachment Protection:** %s (%d channels)\n"+
			"%s **Spam Protection:** %s\n"+
			"%s **Webhook Protection:** %s\n"+
			"%s **Invite Protection:** %s\n"+
			"%s **Raiding Protection:** %s\n"+
			"%s **Anti-Nuke • Sentinel:** %s (46 modules)\n"+
			"%s **Hierarchy Shield:** %s\n"+
			"%s **Server Verification:** %s\n\n*Use `/security` to configure these features.*",
			ui.E("dw_block"), st(g.SecBadWords), len(g.BadWordsList),
			ui.E("dw_bot"), st(g.SecBotProtection), len(g.AllowedBots),
			ui.E("dw_link"), st(g.SecURLProtection), len(g.AllowedURLChannels),
			ui.E("dw_logs"), st(g.SecAttachmentProtection), len(g.AllowedAttachChannels),
			ui.E("dw_clock"), st(g.SecSpamProtection),
			ui.E("dw_shield"), st(g.SecWebhookProtection),
			ui.E("dw_block"), st(g.SecInviteProtection),
			ui.E("dw_dot"), st(g.SecRaidProtection),
			ui.E("dw_shield"), st(g.SecAntiNuke),
			ui.E("dw_crown"), st(g.SecHierarchyShield),
			ui.E("dw_shield"), st(g.SecVerification),
		)
		respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_shield")+" Security Status", desc, ui.ColorGraphite))

	case "ban":
		g := store.GetGuild(i.GuildID)
		if g.HierarchyPaused {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_clock")+" Commands Paused", "Moderation commands are currently paused by the Server Owner.", ui.ColorGraphite))
			return
		}
		ok, msg := sec.CheckHierarchyLimit(s, i.GuildID, userID, "ban")
		if !ok {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_shield")+" Blocked", msg, ui.ColorAlertRed))
			return
		}
		targetID := i.OptionString("user")
		reason := i.OptionString("reason")
		if reason == "" {
			reason = "Banned via DARKWALL"
		}
		if err := s.GuildBanCreateWithReason(i.GuildID, targetID, reason, 1); err != nil {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" Error", err.Error(), ui.ColorAlertRed))
		} else {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_shield")+" Member Banned", fmt.Sprintf("Banned <@%s> (`%s`).", targetID, reason), ui.ColorEmerald))
		}

	case "unban":
		targetID := strings.TrimSpace(i.OptionString("userid"))
		reason := i.OptionString("reason")
		if reason == "" {
			reason = "Unbanned via DARKWALL"
		}
		if err := s.GuildBanDelete(i.GuildID, targetID); err != nil {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" Error", err.Error(), ui.ColorAlertRed))
		} else {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_shield")+" Member Unbanned", fmt.Sprintf("Unbanned `%s` (`%s`).", targetID, reason), ui.ColorEmerald))
		}

	case "kick":
		g := store.GetGuild(i.GuildID)
		if g.HierarchyPaused {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_clock")+" Commands Paused", "Moderation commands are currently paused by the Server Owner.", ui.ColorGraphite))
			return
		}
		ok, msg := sec.CheckHierarchyLimit(s, i.GuildID, userID, "kick")
		if !ok {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_shield")+" Blocked", msg, ui.ColorAlertRed))
			return
		}
		targetID := i.OptionString("user")
		reason := i.OptionString("reason")
		if reason == "" {
			reason = "Kicked via DARKWALL"
		}
		if err := s.GuildMemberDeleteWithReason(i.GuildID, targetID, reason); err != nil {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" Error", err.Error(), ui.ColorAlertRed))
		} else {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_shield")+" Member Kicked", fmt.Sprintf("Kicked <@%s> (`%s`).", targetID, reason), ui.ColorEmerald))
		}

	case "timeout":
		g := store.GetGuild(i.GuildID)
		if g.HierarchyPaused {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_clock")+" Commands Paused", "Moderation commands are currently paused by the Server Owner.", ui.ColorGraphite))
			return
		}
		ok, msg := sec.CheckHierarchyLimit(s, i.GuildID, userID, "timeout")
		if !ok {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_shield")+" Blocked", msg, ui.ColorAlertRed))
			return
		}
		targetID := i.OptionString("user")
		mins := i.OptionInt("minutes")
		until := time.Now().Add(time.Duration(mins) * time.Minute)
		if err := s.GuildMemberTimeout(i.GuildID, targetID, &until); err != nil {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" Error", err.Error(), ui.ColorAlertRed))
		} else {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_clock")+" Member Timed Out", fmt.Sprintf("Timed out <@%s> for `%d` minutes.", targetID, mins), ui.ColorEmerald))
		}

	case "untimeout":
		targetID := i.OptionString("user")
		if err := s.GuildMemberTimeout(i.GuildID, targetID, nil); err != nil {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" Error", err.Error(), ui.ColorAlertRed))
		} else {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_shield")+" Timeout Removed", fmt.Sprintf("Removed timeout from <@%s>.", targetID), ui.ColorEmerald))
		}

	case "warn":
		targetID := i.OptionString("user")
		reason := i.OptionString("reason")
		if reason == "" {
			reason = "Warned via DARKWALL"
		}
		totalWarns := sec.AddWarning(i.GuildID, targetID, reason)
		respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" Member Warned", fmt.Sprintf("Warned <@%s> (`%s`)\n**Total Warnings:** `%d`", targetID, reason, totalWarns), ui.ColorGraphite))

	case "clearwarning":
		targetID := i.OptionString("user")
		sec.ClearWarnings(i.GuildID, targetID)
		respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_shield")+" Warnings Cleared", fmt.Sprintf("Cleared all warnings for <@%s>.", targetID), ui.ColorEmerald))
	}
}

func promptUnlockModal(i *RawInteraction, targetPanel string) {
	respondModal(i, "modal_unlock_"+targetPanel, "Enter Password", []discordgo.TextInput{
		{CustomID: "pw_input", Label: "Password", Placeholder: "Enter the server password", Style: discordgo.TextInputShort, Required: true},
	})
}

func handleModalSubmit(s *discordgo.Session, i *RawInteraction, store *database.Store, sec *security.Engine, cfg *config.Config) {
	cid := i.Data.CustomID
	g := store.GetGuild(i.GuildID)
	userID := i.UserID()
	vals := i.ModalValues()
	val := ""
	if len(vals) > 0 {
		val = strings.TrimSpace(vals[0])
	}

	guild, _ := s.State.Guild(i.GuildID)
	guildOwner := ""
	if guild != nil {
		guildOwner = guild.OwnerID
	}
	_, planTier := store.IsGuildLicensed(i.GuildID, guildOwner, cfg.BotOwnerID)

	if cid == "modal_create_password" {
		pw2 := ""
		if len(vals) > 1 {
			pw2 = strings.TrimSpace(vals[1])
		}
		if val != pw2 {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" Password Mismatch", "Both password fields must match.", ui.ColorAlertRed))
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(val), bcrypt.DefaultCost)
		if err != nil {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" Error", err.Error(), ui.ColorAlertRed))
			return
		}
		g.PasswordHash = string(hash)
		g.FailedAttempts = 0
		store.SaveGuild(g)
		store.GrantUnlock(i.GuildID, userID, 15*time.Minute)
		respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_shield")+" Password Created Successfully", "The server password has been set. From now on everyone — you included — must enter it every time they change the bot's settings.", ui.ColorEmerald))
		return
	}

	if strings.HasPrefix(cid, "modal_unlock_") {
		if time.Now().Before(g.LockoutUntil) {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" Security Lockout Active", fmt.Sprintf("Try again <t:%d:R>.", g.LockoutUntil.Unix()), ui.ColorAlertRed))
			return
		}
		if err := bcrypt.CompareHashAndPassword([]byte(g.PasswordHash), []byte(val)); err != nil {
			g.FailedAttempts++
			if g.FailedAttempts >= 5 {
				g.LockoutUntil = time.Now().Add(10 * time.Minute)
				g.FailedAttempts = 0
				if guild != nil {
					if dm, err := s.UserChannelCreate(guild.OwnerID); err == nil {
						_, _ = ui.SendV2ChannelMessage(s.Token, dm.ID, ui.BuildStatusCardV2(ui.E("dw_block")+" Password Lockout Alert", fmt.Sprintf("5 failed password attempts in **%s** by <@%s>. Locked for 10 minutes.", guild.Name, userID), ui.ColorAlertRed))
					}
				}
			}
			store.SaveGuild(g)
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" Invalid Password", "Access denied.", ui.ColorAlertRed))
			return
		}
		g.FailedAttempts = 0
		store.SaveGuild(g)
		store.GrantUnlock(i.GuildID, userID, 15*time.Minute)
		if strings.HasSuffix(cid, "security") {
			respondV2(s, i, cfg, false, true, ui.BuildSecurityCenterV2(g, planTier, cfg.DashboardURL))
		} else {
			respondV2(s, i, cfg, false, true, ui.BuildSetupV2(g, cfg.DashboardURL))
		}
		return
	}

	if strings.HasPrefix(cid, "modal_set_limit_") {
		action := strings.TrimPrefix(cid, "modal_set_limit_")
		if n, err := strconv.Atoi(val); err == nil && n >= 1 && n <= 100 {
			switch action {
			case "ban":
				g.DailyBanLimit = n
			case "kick":
				g.DailyKickLimit = n
			case "timeout":
				g.DailyTimeoutLimit = n
			}
			store.SaveGuild(g)
		}
		respondV2(s, i, cfg, false, true, ui.BuildSecurityModuleDetailV2(g, "hierarchy", planTier))
		return
	}

	switch cid {
	case "modal_add_badword":
		if val != "" {
			g.BadWordsList = append(g.BadWordsList, val)
			store.SaveGuild(g)
		}
		respondV2(s, i, cfg, false, true, ui.BuildSecurityModuleDetailV2(g, "badwords", planTier))
	case "modal_add_bot":
		if val != "" {
			g.AllowedBots = append(g.AllowedBots, val)
			store.SaveGuild(g)
		}
		respondV2(s, i, cfg, false, true, ui.BuildSecurityModuleDetailV2(g, "bot", planTier))
	case "modal_add_webhook":
		if val != "" {
			g.AllowedWebhooks = append(g.AllowedWebhooks, val)
			store.SaveGuild(g)
		}
		respondV2(s, i, cfg, false, true, ui.BuildSecurityModuleDetailV2(g, "webhook", planTier))
	case "modal_set_invite":
		g.OfficialInvite = val
		store.SaveGuild(g)
		respondV2(s, i, cfg, false, true, ui.BuildSecurityModuleDetailV2(g, "invite", planTier))
	case "modal_setup_nick":
		g.NickPrefix = val
		if len(vals) > 1 {
			g.NickSuffix = strings.TrimSpace(vals[1])
		}
		store.SaveGuild(g)
		respondV2(s, i, cfg, false, true, ui.BuildSetupSubPageV2(g, "nick"))
	case "modal_setup_welcome":
		if val != "" {
			g.WelcomeMessage = val
		}
		if len(vals) > 1 {
			g.WelcomeImage = strings.TrimSpace(vals[1])
		}
		store.SaveGuild(g)
		respondV2(s, i, cfg, false, true, ui.BuildSetupSubPageV2(g, "welcome"))
	}
}

func handleComponent(s *discordgo.Session, i *RawInteraction, store *database.Store, sec *security.Engine, cfg *config.Config) {
	cid := i.Data.CustomID
	userID := i.UserID()

	// Modal-opening actions must open a modal directly (type 9), not defer
	isModalTrigger := cid == "hierarchy_limit_select" ||
		cid == "mod_add_badword" ||
		cid == "mod_add_bot" ||
		cid == "mod_add_webhook" ||
		cid == "mod_set_invite" ||
		cid == "setup_modal_welcome" ||
		cid == "setup_modal_nick"

	if !isModalTrigger {
		// Immediately acknowledge component interaction within <200ms so Discord never shows "didn't respond in time"
		_ = ui.SendDeferredInteraction(i.ID, i.Token, 6, true)
	}

	if cid == "dashboard_coming_soon" {
		respondV2(s, i, cfg, false, true, ui.BuildDashboardComingSoonV2(cfg.BotOwnerID))
		return
	}

	if cid == "help_menu_select" {
		vals := i.Data.Values
		if len(vals) > 0 {
			respondV2(s, i, cfg, true, false, ui.BuildHelpV2(vals[0], userID, cfg.BotOwnerID, store.Global.SupportInvite, cfg.DashboardURL))
		}
		return
	}

	if cid == "help_close_btn" {
		if i.Message != nil && i.Message.ID != "" {
			_ = s.ChannelMessageDelete(i.ChannelID, i.Message.ID)
		}
		return
	}

	if strings.HasPrefix(cid, "raid_verify_") {
		targetGuildID := strings.TrimPrefix(cid, "raid_verify_")
		_ = s.GuildMemberMute(targetGuildID, userID, false)
		respondV2(s, i, cfg, true, false, ui.BuildStatusCardV2(ui.E("dw_shield")+" Verification Passed", "Your quarantine mute has been lifted.", ui.ColorEmerald))
		return
	}

	if cid == "verify_member_btn" {
		if i.GuildID == "" {
			return
		}
		g := store.GetGuild(i.GuildID)
		if g.VerifiedRole == "" {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" Not Configured", "Verified role has not been set by an admin yet.", ui.ColorAlertRed))
			return
		}
		if err := s.GuildMemberRoleAdd(i.GuildID, userID, g.VerifiedRole); err != nil {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" Verification Failed", "Move DARKWALL's role above the Verified role in Server Settings.", ui.ColorAlertRed))
		} else {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_shield")+" Verified", "You now have full access to the server.", ui.ColorEmerald))
		}
		return
	}

	if cid == "ticket_open_btn" {
		if i.GuildID == "" {
			return
		}
		g := store.GetGuild(i.GuildID)
		if g.TicketOnePerUser {
			if existingCh := sec.GetOpenTicket(i.GuildID, userID); existingCh != "" {
				if _, err := s.Channel(existingCh); err == nil {
					respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_clock")+" Ticket Already Open", fmt.Sprintf("You already have an active ticket: <#%s>", existingCh), ui.ColorGraphite))
					return
				}
				sec.ClearTicketByChannel(existingCh)
			}
		}

		suffix := userID
		if len(userID) > 4 {
			suffix = userID[len(userID)-4:]
		}
		overwrites := []*discordgo.PermissionOverwrite{
			{ID: i.GuildID, Type: discordgo.PermissionOverwriteTypeRole, Deny: discordgo.PermissionViewChannel},
			{ID: userID, Type: discordgo.PermissionOverwriteTypeMember, Allow: discordgo.PermissionViewChannel | discordgo.PermissionSendMessages | discordgo.PermissionAttachFiles},
			{ID: s.State.User.ID, Type: discordgo.PermissionOverwriteTypeMember, Allow: discordgo.PermissionViewChannel | discordgo.PermissionSendMessages | discordgo.PermissionManageChannels},
		}
		if g.TicketStaffRole != "" {
			overwrites = append(overwrites, &discordgo.PermissionOverwrite{
				ID:    g.TicketStaffRole,
				Type:  discordgo.PermissionOverwriteTypeRole,
				Allow: discordgo.PermissionViewChannel | discordgo.PermissionSendMessages | discordgo.PermissionAttachFiles,
			})
		}

		ch, err := s.GuildChannelCreateComplex(i.GuildID, discordgo.GuildChannelCreateData{
			Name:                 "ticket-" + suffix,
			Type:                 discordgo.ChannelTypeGuildText,
			ParentID:             g.TicketCategory,
			PermissionOverwrites: overwrites,
		})
		if err != nil {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" Ticket Failed", "Could not create ticket channel: "+err.Error(), ui.ColorAlertRed))
			return
		}

		sec.SetOpenTicket(i.GuildID, userID, ch.ID)
		staffPing := ""
		if g.TicketStaffRole != "" {
			staffPing = fmt.Sprintf(" | <@&%s>", g.TicketStaffRole)
		}
		_, _ = ui.SendV2ChannelMessage(s.Token, ch.ID, []interface{}{
			ui.Container(ui.ColorGraphite,
				ui.Text(ui.HeaderLine("SUPPORT")),
				ui.Text(fmt.Sprintf("## %s Private Support Ticket\nWelcome <@%s>%s\nDescribe your issue, order, or report below. Staff will assist you shortly.", ui.E("dw_database"), userID, staffPing)),
				ui.Sep(true),
				ui.Row(ui.Btn("Close Ticket", "ticket_close_btn", ui.BtnDanger, "dw_block")),
			),
		})
		respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_shield")+" Ticket Created", fmt.Sprintf("Your private ticket is ready: <#%s>", ch.ID), ui.ColorEmerald))
		return
	}

	if cid == "ticket_close_btn" {
		sec.ClearTicketByChannel(i.ChannelID)
		respondV2(s, i, cfg, false, false, ui.BuildStatusCardV2(ui.E("dw_clock")+" Closing Ticket", fmt.Sprintf("Closed by <@%s>. Deleting channel in 5 seconds...", userID), ui.ColorGraphite))
		go func(chID string) {
			time.Sleep(5 * time.Second)
			_, _ = s.ChannelDelete(chID)
		}(i.ChannelID)
		return
	}

	if i.GuildID == "" {
		return
	}
	if !store.IsUnlocked(i.GuildID, userID, cfg.BotOwnerID) {
		respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_clock")+" Session Expired", "Run `/security` or `/setup` again.", ui.ColorGraphite))
		return
	}

	guild, _ := s.State.Guild(i.GuildID)
	guildOwner := ""
	if guild != nil {
		guildOwner = guild.OwnerID
	}
	_, planTier := store.IsGuildLicensed(i.GuildID, guildOwner, cfg.BotOwnerID)
	g := store.GetGuild(i.GuildID)

	if strings.HasPrefix(cid, "sec_open_") {
		mod := strings.TrimPrefix(cid, "sec_open_")
		respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, mod, planTier))
		return
	}
	if cid == "sec_back_main" {
		respondV2(s, i, cfg, true, true, ui.BuildSecurityCenterV2(g, planTier, cfg.DashboardURL))
		return
	}
	if strings.HasPrefix(cid, "pen_open_") {
		mod := strings.TrimPrefix(cid, "pen_open_")
		respondV2(s, i, cfg, true, true, ui.BuildPenaltyPageV2(g, mod))
		return
	}
	if strings.HasPrefix(cid, "setup_open_") {
		sub := strings.TrimPrefix(cid, "setup_open_")
		respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, sub))
		return
	}
	if cid == "setup_back_main" {
		respondV2(s, i, cfg, true, true, ui.BuildSetupV2(g, cfg.DashboardURL))
		return
	}

	vals := i.Data.Values
	if len(vals) > 0 {
		selected := vals[0]
		if cid == "hierarchy_limit_select" {
			respondModal(i, "modal_set_limit_"+selected, "Set Daily "+strings.ToUpper(selected)+" Limit", []discordgo.TextInput{
				{CustomID: "val", Label: "Daily limit per moderator (1-100)", Placeholder: "e.g. 5", Style: discordgo.TextInputShort, Required: true},
			})
			return
		}

		if strings.HasPrefix(cid, "pen_set_") {
			mod := strings.TrimPrefix(cid, "pen_set_")
			mins := 5
			_, _ = fmt.Sscanf(selected, "%d", &mins)
			switch mod {
			case "badwords":
				g.BadWordsTimeoutMin = mins
			case "bot":
				g.BotTimeoutMin = mins
			case "url":
				g.URLTimeoutMin = mins
			case "attach":
				g.AttachTimeoutMin = mins
			case "spam":
				g.SpamTimeoutMin = mins
			case "webhook":
				g.WebhookTimeoutMin = mins
			}
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildPenaltyPageV2(g, mod))
			return
		}

		switch cid {
		case "mod_select_url_ch":
			g.AllowedURLChannels = vals
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "url", planTier))
			return
		case "mod_select_attach_ch":
			g.AllowedAttachChannels = vals
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "attach", planTier))
			return
		case "mod_select_invite_users":
			g.AllowedInviteUsers = vals
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "invite", planTier))
			return
		case "mod_select_antinuke_users":
			g.AntiNukeWhitelist = vals
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "antinuke", planTier))
			return
		case "mod_select_verify_role":
			g.VerifiedRole = selected
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "verify", planTier))
			return
		case "tune_raid_count":
			_, _ = fmt.Sscanf(selected, "%d", &g.RaidJoinThreshold)
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "raid_tune", planTier))
			return
		case "tune_raid_age":
			_, _ = fmt.Sscanf(selected, "%d", &g.RaidAccountAgeHr)
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "raid_tune", planTier))
			return
		case "rl_strictness_select":
			g.RateLimitMode = selected
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "ratelimit", planTier))
			return
		case "set_ch_welcome":
			g.WelcomeChannel = selected
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "welcome"))
			return
		case "set_ch_goodbye":
			g.GoodbyeChannel = selected
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "goodbye"))
			return
		case "set_ch_invites":
			g.InviteTrackingChannel = selected
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "invites"))
			return
		case "set_ch_afk":
			g.AFKChannel = selected
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "afk"))
			return
		case "set_ch_tempvc":
			g.TempVCTrigger = selected
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "tempvc"))
			return
		case "set_ch_all_logs":
			g.BanLogChannel, g.RoleLogChannel, g.VCLogChannel, g.MsgLogChannel, g.ServerLogChannel = selected, selected, selected, selected, selected
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "logs"))
			return
		case "set_role_common":
			g.CommonRole = selected
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "commonrole"))
			return
		case "set_ch_ticket_cat":
			g.TicketCategory = selected
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "tickets"))
			return
		case "set_role_ticket_staff":
			g.TicketStaffRole = selected
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "tickets"))
			return
		case "set_role_admin":
			g.AdminApprovalRole = selected
			store.SaveGuild(g)
			respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "adminrole"))
			return
		}
	}

	if strings.HasPrefix(cid, "mod_arm_") || strings.HasPrefix(cid, "mod_off_") {
		isArm := strings.HasPrefix(cid, "mod_arm_")
		mod := strings.TrimPrefix(strings.TrimPrefix(cid, "mod_arm_"), "mod_off_")
		switch mod {
		case "badwords":
			g.SecBadWords = isArm
		case "bot":
			g.SecBotProtection = isArm
		case "url":
			g.SecURLProtection = isArm
		case "attach":
			g.SecAttachmentProtection = isArm
		case "spam":
			g.SecSpamProtection = isArm
		case "webhook":
			g.SecWebhookProtection = isArm
		case "invite":
			g.SecInviteProtection = isArm
		case "raid":
			g.SecRaidProtection = isArm
		case "antinuke":
			bypassed := userID == cfg.BotOwnerID || planTier == "owner"
			for _, id := range store.Global.AntiNukeBypassGuilds {
				if id == i.GuildID {
					bypassed = true
				}
			}
			if isArm && guild != nil && guild.MemberCount < 100 && !bypassed {
				respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_shield")+" Member Threshold Required", "Sentinel Anti-Nuke requires **100+ members** (or an Anti-Nuke Pass from Developer **Error**).", ui.ColorGraphite))
				return
			}
			g.SecAntiNuke = isArm
		case "hierarchy":
			g.SecHierarchyShield = isArm
		case "verify":
			g.SecVerification = isArm
		}
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, mod, planTier))
		return
	}

	switch cid {
	case "mod_toggle_aimode":
		if planTier == "basic" {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_ai")+" AI Mode — Paid Upgrade Required", "**AI Mode** is available exclusively on the **BOT + AI** plan. Contact Developer **Error** to upgrade!", ui.ColorGraphite))
			return
		}
		if (planTier == "ai" || planTier == "friend") && g.CustomAIAPIKey == "" {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_ai")+" API Key Missing", "Please set your Groq/Gemini API key first using `/setapikey <key>`.", ui.ColorGraphite))
			return
		}
		g.SecBadWordsAI = !g.SecBadWordsAI
		if g.SecBadWordsAI {
			g.SecBadWords = true
		}
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "badwords", planTier))
	case "mod_add_badword":
		respondModal(i, "modal_add_badword", "Block Bad Word", []discordgo.TextInput{
			{CustomID: "val", Label: "Word or Phrase", Style: discordgo.TextInputShort, Required: true},
		})
	case "mod_clear_badwords":
		g.BadWordsList = nil
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "badwords", planTier))
	case "mod_list_badwords":
		words := "No blocked words configured."
		if len(g.BadWordsList) > 0 {
			words = "`" + strings.Join(g.BadWordsList, "`, `") + "`"
		}
		respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_logs")+" Blocked Bad Words", words, ui.ColorGraphite))
	case "mod_add_bot":
		respondModal(i, "modal_add_bot", "Allow Bot User ID", []discordgo.TextInput{
			{CustomID: "val", Label: "Bot User ID", Placeholder: "Enter one Bot ID (e.g., 123456789)", Style: discordgo.TextInputShort, Required: true},
		})
	case "mod_clear_bots":
		g.AllowedBots = nil
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "bot", planTier))
	case "mod_clear_url_ch":
		g.AllowedURLChannels = nil
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "url", planTier))
	case "mod_clear_attach_ch":
		g.AllowedAttachChannels = nil
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "attach", planTier))
	case "mod_add_webhook":
		respondModal(i, "modal_add_webhook", "Allow Webhook ID", []discordgo.TextInput{
			{CustomID: "val", Label: "Webhook ID", Style: discordgo.TextInputShort, Required: true},
		})
	case "mod_toggle_edit_invite":
		g.InviteEditProtection = !g.InviteEditProtection
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "invite", planTier))
	case "mod_set_invite":
		respondModal(i, "modal_set_invite", "Official Server Invite", []discordgo.TextInput{
			{CustomID: "val", Label: "Permanent Invite URL", Style: discordgo.TextInputShort, Required: true},
		})
	case "mod_open_raid_tune":
		respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "raid_tune", planTier))
	case "mod_open_antinuke_modules":
		respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "antinuke_modules", planTier))
	case "mod_toggle_hierarchy_pause":
		g.HierarchyPaused = !g.HierarchyPaused
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "hierarchy", planTier))
	case "mod_toggle_autostaff":
		g.AutoVerifyStaff = !g.AutoVerifyStaff
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSecurityModuleDetailV2(g, "verify", planTier))
	case "mod_post_verify_panel":
		_, _ = ui.SendV2ChannelMessage(s.Token, i.ChannelID, []interface{}{
			ui.Container(ui.ColorGraphite,
				ui.Text(ui.HeaderLine("VERIFICATION")),
				ui.Text(fmt.Sprintf("## %sServer Verification\nPress **Verify** below to confirm you are human and unlock the server.", ui.IconPrefix("dw_shield"))),
				ui.Sep(true),
				ui.Row(ui.Btn("Verify", "verify_member_btn", ui.BtnSuccess, "dw_shield")),
			),
		})
		respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_shield")+" Verification Panel Posted", "Members can now click **Verify** in this channel.", ui.ColorEmerald))
	case "sec_backup_1":
		if err := sec.CreateBackup(s, i.GuildID, 1, "Manual Snapshot"); err != nil {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_block")+" Backup Failed", err.Error(), ui.ColorAlertRed))
		} else {
			respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_database")+" Backup Saved", "Roles, categories & channels saved to **Slot 1**.", ui.ColorEmerald))
		}
	case "setup_toggle_dragme":
		g.DragMeEnabled = !g.DragMeEnabled
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSetupV2(g, cfg.DashboardURL))
	case "setup_toggle_mentiondm":
		g.MentionDM = !g.MentionDM
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSetupV2(g, cfg.DashboardURL))
	case "setup_off_welcome":
		g.WelcomeChannel = ""
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "welcome"))
	case "setup_off_goodbye":
		g.GoodbyeChannel = ""
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "goodbye"))
	case "setup_off_invites":
		g.InviteTrackingChannel = ""
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "invites"))
	case "setup_off_afk":
		g.AFKChannel = ""
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "afk"))
	case "setup_off_tempvc":
		g.TempVCTrigger = ""
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "tempvc"))
	case "setup_off_logs":
		g.BanLogChannel, g.RoleLogChannel, g.VCLogChannel, g.MsgLogChannel, g.ServerLogChannel = "", "", "", "", ""
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "logs"))
	case "setup_clear_nick":
		g.NickPrefix, g.NickSuffix = "", ""
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "nick"))
	case "setup_off_commonrole":
		g.CommonRole = ""
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "commonrole"))
	case "setup_toggle_ticket_one":
		g.TicketOnePerUser = !g.TicketOnePerUser
		store.SaveGuild(g)
		respondV2(s, i, cfg, true, true, ui.BuildSetupSubPageV2(g, "tickets"))
	case "setup_post_ticket_panel":
		_, _ = ui.SendV2ChannelMessage(s.Token, i.ChannelID, []interface{}{
			ui.Container(ui.ColorGraphite,
				ui.Text(ui.HeaderLine("SUPPORT")),
				ui.Text(fmt.Sprintf("## %sSupport Tickets\nNeed help from staff? Press **Open Ticket** below to create a private support channel.", ui.IconPrefix("dw_database"))),
				ui.Sep(true),
				ui.Row(ui.Btn("Open Ticket", "ticket_open_btn", ui.BtnSuccess, "dw_database")),
			),
		})
		respondV2(s, i, cfg, false, true, ui.BuildStatusCardV2(ui.E("dw_shield")+" Ticket Panel Posted", "Users can now open private support tickets in this channel.", ui.ColorEmerald))
	case "setup_modal_welcome":
		respondModal(i, "modal_setup_welcome", "Welcome Message & Banner", []discordgo.TextInput{
			{CustomID: "msg", Label: "Welcome Message ({member})", Placeholder: "Welcome {member}!", Style: discordgo.TextInputParagraph, Required: false},
			{CustomID: "img", Label: "Welcome Image/GIF URL (Optional)", Style: discordgo.TextInputShort, Required: false},
		})
	case "setup_modal_nick":
		respondModal(i, "modal_setup_nick", "Nickname Prefix / Suffix", []discordgo.TextInput{
			{CustomID: "prefix", Label: "Nickname Prefix", Placeholder: "[DW]", Style: discordgo.TextInputShort, Required: false},
			{CustomID: "suffix", Label: "Nickname Suffix", Placeholder: "| VIP", Style: discordgo.TextInputShort, Required: false},
		})
	}
}

func BuildGuildStatusBoard(s *discordgo.Session, g *database.GuildConfig, planTier string) []interface{} {
	guildName := "Server"
	totalMems, onlineMems, voiceUsers, textChs, voiceChs, roleCnt := 0, 0, 0, 0, 0, 0
	if guild, err := s.State.Guild(g.GuildID); err == nil && guild != nil {
		guildName = guild.Name
		totalMems = guild.MemberCount
		voiceUsers = len(guild.VoiceStates)
		roleCnt = len(guild.Roles)
		for _, ch := range guild.Channels {
			if ch.Type == discordgo.ChannelTypeGuildVoice || ch.Type == discordgo.ChannelTypeGuildStageVoice {
				voiceChs++
			} else if ch.Type == discordgo.ChannelTypeGuildText || ch.Type == discordgo.ChannelTypeGuildNews {
				textChs++
			}
		}
		for _, p := range guild.Presences {
			if p.Status != discordgo.StatusOffline {
				onlineMems++
			}
		}
		if onlineMems == 0 && totalMems > 0 {
			onlineMems = 1
		}
	}
	flags := []bool{
		g.SecBadWords, g.SecBotProtection, g.SecURLProtection, g.SecAttachmentProtection,
		g.SecSpamProtection, g.SecWebhookProtection, g.SecInviteProtection, g.SecRaidProtection,
		g.SecAntiNuke, g.SecHierarchyShield, g.SecVerification,
	}
	armed := 0
	for _, f := range flags {
		if f {
			armed++
		}
	}
	return ui.BuildChannelStatusBoardV2(guildName, totalMems, onlineMems, voiceUsers, textChs, voiceChs, roleCnt, armed, planTier, g.RateLimitMode, s.HeartbeatLatency().Milliseconds(), time.Now().Unix())
}
