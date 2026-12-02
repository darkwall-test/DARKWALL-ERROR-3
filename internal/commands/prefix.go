package commands

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"darkwall-security-bot/internal/config"
	"darkwall-security-bot/internal/database"
	"darkwall-security-bot/internal/security"
	"darkwall-security-bot/internal/ui"

	"github.com/bwmarrin/discordgo"
)

func scheduleDelete(s *discordgo.Session, channelID, msgID string, delay time.Duration) {
	if msgID == "" {
		return
	}
	go func() {
		time.Sleep(delay)
		_ = s.ChannelMessageDelete(channelID, msgID)
	}()
}

func replyV2AutoDelete(s *discordgo.Session, m *discordgo.MessageCreate, title, body string, color int) {
	if m.GuildID != "" {
		scheduleDelete(s, m.ChannelID, m.ID, 10*time.Second)
	}
	sentID, err := ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(title, body, color))
	if err == nil && m.GuildID != "" && sentID != "" {
		scheduleDelete(s, m.ChannelID, sentID, 50*time.Second)
	}
}

func HandlePrefixCommand(s *discordgo.Session, m *discordgo.MessageCreate, store *database.Store, sec *security.Engine, cfg *config.Config) {
	if m.Author == nil || m.Author.Bot {
		return
	}

	isDM := m.GuildID == ""
	prefix := "!"
	if !isDM {
		for _, bUser := range store.Global.BlacklistedUsers {
			if m.Author.ID == bUser && m.Author.ID != cfg.BotOwnerID {
				return
			}
		}
		g := store.GetGuild(m.GuildID)
		prefix = g.Prefix
	}

	// Direct DM Console: Separate experience for Bot Owner vs Customers/Members!
	if isDM {
		content := strings.TrimSpace(m.Content)
		cmdLine := strings.TrimPrefix(content, "!")
		parts := strings.Fields(cmdLine)
		if len(parts) == 0 {
			return
		}
		cmd := strings.ToLower(parts[0])
		args := parts[1:]

		if m.Author.ID == cfg.BotOwnerID {
			if HandleOwnerPrefix(s, m, store, cfg.BotOwnerID, cmd, args) {
				return
			}
			if cmd == "help" || cmd == "h" || cmd == "commands" {
				_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildHelpV2("home", m.Author.ID, cfg.BotOwnerID, store.Global.SupportInvite, cfg.DashboardURL))
				return
			}
			if cmd == "plans" || cmd == "buy" {
				_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildPlansV2(cfg.PlanBasicPrice, cfg.PlanAIPrice, cfg.PaymentUPI, cfg.PaymentPayPal, cfg.BotOwnerID, cfg.DashboardURL))
				return
			}
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(
				ui.E("dw_crown")+" Developer Error • DM Command Console",
				"**Your Exclusive Owner Commands:**\n◇ `!genkey <days> <basic|ai>` — generate license key\n◇ `!grantfriend <guild_id> [days]` — grant friend BYOK pass\n◇ `!grantowner <guild_id>` — grant unrestricted owner tier\n◇ `!revokekey <key|guild_id>` — revoke license\n◇ `!servers` • `!status` • `!setavatar` • `!setbanner` • `!help` • `!plans`",
				ui.ColorGraphite,
			))
			return
		}

		// Non-owner Customer / Member DM -> Separate Customer Portal (Never reveals owner commands!)
		_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildCustomerDMV2(cfg.PlanBasicPrice, cfg.PlanAIPrice, cfg.PaymentUPI, cfg.PaymentPayPal, cfg.BotOwnerID, cfg.DashboardURL))
		return
	}

	if !strings.HasPrefix(m.Content, prefix) {
		if len(m.Mentions) > 0 && m.Mentions[0].ID == s.State.User.ID && len(strings.Fields(m.Content)) == 1 {
			guild, _ := s.State.Guild(m.GuildID)
			guildOwner := ""
			if guild != nil {
				guildOwner = guild.OwnerID
			}
			if ok, _ := store.IsGuildLicensed(m.GuildID, guildOwner, cfg.BotOwnerID); ok {
				handleBotMentionVC(s, m)
			}
		}
		return
	}

	parts := strings.Fields(strings.TrimPrefix(m.Content, prefix))
	if len(parts) == 0 {
		return
	}
	cmd := strings.ToLower(parts[0])
	args := parts[1:]

	if store.Global.MaintenanceMode && m.Author.ID != cfg.BotOwnerID {
		replyV2AutoDelete(s, m, ui.E("dw_settings")+" Maintenance Mode", "DARKWALL is undergoing maintenance by Developer **Error**.", ui.ColorGraphite)
		return
	}

	// Owner-only commands silently ignored if run by anyone else (including other server owners)
	if HandleOwnerPrefix(s, m, store, cfg.BotOwnerID, cmd, args) {
		return
	}

	if cmd == "help" || cmd == "h" || cmd == "commands" {
		_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildHelpV2("home", m.Author.ID, cfg.BotOwnerID, store.Global.SupportInvite, cfg.DashboardURL))
		return
	}
	if cmd == "plans" || cmd == "buy" {
		_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildPlansV2(cfg.PlanBasicPrice, cfg.PlanAIPrice, cfg.PaymentUPI, cfg.PaymentPayPal, cfg.BotOwnerID, cfg.DashboardURL))
		return
	}
	if cmd == "dashboard" || cmd == "dash" {
		if strings.TrimSpace(cfg.DashboardURL) != "" {
			replyV2AutoDelete(s, m, ui.E("dw_crown")+" DARKWALL Web Dashboard", fmt.Sprintf("[Open Web Control Panel](%s)", cfg.DashboardURL), ui.ColorGraphite)
		} else {
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildDashboardComingSoonV2(cfg.BotOwnerID))
		}
		return
	}

	guild, _ := s.State.Guild(m.GuildID)
	guildName := "This Server"
	guildOwner := ""
	if guild != nil {
		guildName = guild.Name
		guildOwner = guild.OwnerID
	}
	if licensed, _ := store.IsGuildLicensed(m.GuildID, guildOwner, cfg.BotOwnerID); !licensed {
		_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildLockedV2(guildName, cfg.BotOwnerID, store.Global.SupportInvite, cfg.DashboardURL))
		return
	}

	switch cmd {
	case "ping", "p":
		replyV2AutoDelete(s, m, ui.E("dw_dot")+" DARKWALL Latency", fmt.Sprintf("**Gateway Ping:** `%dms`\n**Engine:** Go Native Concurrency", s.HeartbeatLatency().Milliseconds()), ui.ColorGraphite)
	case "serverinfo", "si":
		if gObj, err := s.Guild(m.GuildID); err == nil {
			replyV2AutoDelete(s, m, ui.E("dw_logs")+" "+gObj.Name, fmt.Sprintf("**Owner:** <@%s>\n**Members:** `%d`\n**Roles:** `%d`\n**ID:** `%s`", gObj.OwnerID, gObj.MemberCount, len(gObj.Roles), gObj.ID), ui.ColorGraphite)
		}
	case "userinfo", "ui":
		target := m.Author
		if len(m.Mentions) > 0 {
			target = m.Mentions[0]
		}
		created, _ := discordgo.SnowflakeTimestamp(target.ID)
		replyV2AutoDelete(s, m, ui.E("dw_bot")+" User Intel", fmt.Sprintf("**User:** <@%s> (`%s`)\n**Created:** <t:%d:R>", target.ID, target.ID, created.Unix()), ui.ColorGraphite)
	case "avatar", "av":
		target := m.Author
		if len(m.Mentions) > 0 {
			target = m.Mentions[0]
		}
		replyV2AutoDelete(s, m, ui.E("dw_bot")+" "+target.Username+"'s Avatar", fmt.Sprintf("[Open Full Resolution Avatar](%s)", target.AvatarURL("1024")), ui.ColorGraphite)
	case "admins", "adm":
		if guild != nil {
			var admins []string
			for _, mem := range guild.Members {
				if mem.User.Bot {
					continue
				}
				perms, _ := s.UserChannelPermissions(mem.User.ID, m.ChannelID)
				if perms&discordgo.PermissionAdministrator != 0 {
					admins = append(admins, fmt.Sprintf("◇ <@%s>", mem.User.ID))
				}
			}
			if len(admins) == 0 {
				admins = []string{"No cached human admins found."}
			}
			replyV2AutoDelete(s, m, ui.E("dw_shield")+" Server Administrators", strings.Join(admins, "\n"), ui.ColorGraphite)
		}
	case "clear", "cl":
		if !hasPerm(s, m.Author.ID, m.ChannelID, cfg.BotOwnerID, discordgo.PermissionManageMessages) {
			return
		}
		amt := 10
		if len(args) > 0 {
			if n, err := strconv.Atoi(args[0]); err == nil && n >= 1 && n <= 100 {
				amt = n
			}
		}
		if msgs, err := s.ChannelMessages(m.ChannelID, amt, m.ID, "", ""); err == nil {
			var ids []string
			for _, msg := range msgs {
				ids = append(ids, msg.ID)
			}
			_ = s.ChannelMessagesBulkDelete(m.ChannelID, ids)
			replyV2AutoDelete(s, m, ui.E("dw_shield")+" Messages Purged", fmt.Sprintf("Cleared `%d` messages.", len(ids)), ui.ColorEmerald)
		}
	case "serverlock", "sl", "lockdown":
		if !hasPerm(s, m.Author.ID, m.ChannelID, cfg.BotOwnerID, discordgo.PermissionManageChannels) {
			return
		}
		channels, _ := s.GuildChannels(m.GuildID)
		for _, ch := range channels {
			if ch.Type == discordgo.ChannelTypeGuildText {
				_ = s.ChannelPermissionSet(ch.ID, m.GuildID, discordgo.PermissionOverwriteTypeRole, 0, discordgo.PermissionSendMessages)
			}
		}
		replyV2AutoDelete(s, m, ui.E("dw_block")+" SERVER LOCKDOWN ACTIVATED", "All text channels locked.", ui.ColorAlertRed)
	case "unlock", "ul", "serverunlock":
		if !hasPerm(s, m.Author.ID, m.ChannelID, cfg.BotOwnerID, discordgo.PermissionManageChannels) {
			return
		}
		channels, _ := s.GuildChannels(m.GuildID)
		for _, ch := range channels {
			if ch.Type == discordgo.ChannelTypeGuildText {
				_ = s.ChannelPermissionSet(ch.ID, m.GuildID, discordgo.PermissionOverwriteTypeRole, discordgo.PermissionSendMessages, 0)
			}
		}
		replyV2AutoDelete(s, m, ui.E("dw_shield")+" SERVER UNLOCKED", "Channel messaging permissions restored.", ui.ColorEmerald)
	case "muteall", "ma":
		massVoiceModify(s, m, cfg.BotOwnerID, true, true, false, false)
	case "unmuteall", "uma":
		massVoiceModify(s, m, cfg.BotOwnerID, true, false, false, false)
	case "deafenall", "da":
		massVoiceModify(s, m, cfg.BotOwnerID, false, false, true, true)
	case "undeafenall", "uda":
		massVoiceModify(s, m, cfg.BotOwnerID, false, false, true, false)
	case "mutevc", "mvc":
		singleVoiceModify(s, m, cfg.BotOwnerID, true, true, false, false)
	case "unmutevc", "umv":
		singleVoiceModify(s, m, cfg.BotOwnerID, true, false, false, false)
	case "deafenvc", "dvc":
		singleVoiceModify(s, m, cfg.BotOwnerID, false, false, true, true)
	case "undeafenvc", "udv":
		singleVoiceModify(s, m, cfg.BotOwnerID, false, false, true, false)
	case "disconnectall", "dca":
		massVoiceDisconnect(s, m, cfg.BotOwnerID, true)
	case "disconnectvc", "dvv":
		massVoiceDisconnect(s, m, cfg.BotOwnerID, false)
	case "moveall", "mva":
		if len(args) > 0 {
			massVoiceMove(s, m, cfg.BotOwnerID, args[0], true)
		}
	case "movevc", "mvv":
		if len(args) > 0 {
			massVoiceMove(s, m, cfg.BotOwnerID, args[0], false)
		}
	case "vcinfo", "vci", "vcstatus", "vcs":
		if guild != nil {
			replyV2AutoDelete(s, m, ui.E("dw_bot")+" Voice Telemetry", fmt.Sprintf("**Active Voice Users:** `%d`", len(guild.VoiceStates)), ui.ColorGraphite)
		}
	}
}

func hasPerm(s *discordgo.Session, userID, channelID, ownerID string, perm int64) bool {
	if userID == ownerID {
		return true
	}
	p, err := s.UserChannelPermissions(userID, channelID)
	return err == nil && (p&perm != 0 || p&discordgo.PermissionAdministrator != 0)
}

func findUserVC(guild *discordgo.Guild, userID string) string {
	for _, vs := range guild.VoiceStates {
		if vs.UserID == userID {
			return vs.ChannelID
		}
	}
	return ""
}

func handleBotMentionVC(s *discordgo.Session, m *discordgo.MessageCreate) {
	guild, err := s.State.Guild(m.GuildID)
	if err != nil {
		return
	}
	if findUserVC(guild, s.State.User.ID) != "" {
		if vc, ok := s.VoiceConnections[m.GuildID]; ok {
			_ = vc.Disconnect()
		}
		replyV2AutoDelete(s, m, ui.E("dw_bot")+" Disconnected", "Left the voice channel.", ui.ColorGraphite)
		return
	}
	if userVC := findUserVC(guild, m.Author.ID); userVC != "" {
		_, _ = s.ChannelVoiceJoin(m.GuildID, userVC, false, true)
		replyV2AutoDelete(s, m, ui.E("dw_bot")+" Connected", fmt.Sprintf("Joined <#%s>.", userVC), ui.ColorGraphite)
	}
}

func massVoiceModify(s *discordgo.Session, m *discordgo.MessageCreate, ownerID string, setMute, muteVal, setDeaf, deafVal bool) {
	if !hasPerm(s, m.Author.ID, m.ChannelID, ownerID, discordgo.PermissionVoiceMuteMembers) {
		return
	}
	guild, err := s.State.Guild(m.GuildID)
	if err != nil {
		return
	}
	count := 0
	for _, vs := range guild.VoiceStates {
		if setMute {
			_ = s.GuildMemberMute(m.GuildID, vs.UserID, muteVal)
		}
		if setDeaf {
			_ = s.GuildMemberDeafen(m.GuildID, vs.UserID, deafVal)
		}
		count++
	}
	replyV2AutoDelete(s, m, ui.E("dw_bot")+" Server-Wide Voice Action", fmt.Sprintf("Updated voice state for `%d` members.", count), ui.ColorGraphite)
}

func singleVoiceModify(s *discordgo.Session, m *discordgo.MessageCreate, ownerID string, setMute, muteVal, setDeaf, deafVal bool) {
	if !hasPerm(s, m.Author.ID, m.ChannelID, ownerID, discordgo.PermissionVoiceMuteMembers) {
		return
	}
	guild, err := s.State.Guild(m.GuildID)
	if err != nil {
		return
	}
	targetVC := findUserVC(guild, m.Author.ID)
	if targetVC == "" {
		replyV2AutoDelete(s, m, ui.E("dw_block")+" Not in Voice", "Join a voice channel first.", ui.ColorAlertRed)
		return
	}
	count := 0
	for _, vs := range guild.VoiceStates {
		if vs.ChannelID == targetVC {
			if setMute {
				_ = s.GuildMemberMute(m.GuildID, vs.UserID, muteVal)
			}
			if setDeaf {
				_ = s.GuildMemberDeafen(m.GuildID, vs.UserID, deafVal)
			}
			count++
		}
	}
	replyV2AutoDelete(s, m, ui.E("dw_bot")+" VC Action Executed", fmt.Sprintf("Updated `%d` members in <#%s>.", count, targetVC), ui.ColorGraphite)
}

func massVoiceDisconnect(s *discordgo.Session, m *discordgo.MessageCreate, ownerID string, allServer bool) {
	if !hasPerm(s, m.Author.ID, m.ChannelID, ownerID, discordgo.PermissionVoiceMoveMembers) {
		return
	}
	guild, err := s.State.Guild(m.GuildID)
	if err != nil {
		return
	}
	targetVC := findUserVC(guild, m.Author.ID)
	count := 0
	for _, vs := range guild.VoiceStates {
		if allServer || vs.ChannelID == targetVC {
			_ = s.GuildMemberMove(m.GuildID, vs.UserID, nil)
			count++
		}
	}
	replyV2AutoDelete(s, m, ui.E("dw_bot")+" Voice Disconnect", fmt.Sprintf("Disconnected `%d` members.", count), ui.ColorGraphite)
}

func massVoiceMove(s *discordgo.Session, m *discordgo.MessageCreate, ownerID, destChannelID string, allServer bool) {
	if !hasPerm(s, m.Author.ID, m.ChannelID, ownerID, discordgo.PermissionVoiceMoveMembers) {
		return
	}
	destChannelID = strings.Trim(destChannelID, "<#>")
	guild, err := s.State.Guild(m.GuildID)
	if err != nil {
		return
	}
	targetVC := findUserVC(guild, m.Author.ID)
	count := 0
	for _, vs := range guild.VoiceStates {
		if allServer || vs.ChannelID == targetVC {
			_ = s.GuildMemberMove(m.GuildID, vs.UserID, &destChannelID)
			count++
		}
	}
	replyV2AutoDelete(s, m, ui.E("dw_bot")+" Voice Move", fmt.Sprintf("Moved `%d` members to <#%s>.", count, destChannelID), ui.ColorGraphite)
}
