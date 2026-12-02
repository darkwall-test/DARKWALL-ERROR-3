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
	if msgID == "" || channelID == "" {
		return
	}
	go func() {
		time.Sleep(delay)
		_ = s.ChannelMessageDelete(channelID, msgID)
	}()
}

func replyV2AutoDelete(s *discordgo.Session, m *discordgo.MessageCreate, title, body string, color int, isServerOwner bool) {
	botDelay := 50 * time.Second
	if m.GuildID != "" {
		if isServerOwner {
			scheduleDelete(s, m.ChannelID, m.ID, 5*time.Minute)
			botDelay = 5 * time.Minute
		} else {
			scheduleDelete(s, m.ChannelID, m.ID, 10*time.Second)
		}
	}
	sentID, err := ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(title, body, color))
	if err == nil && m.GuildID != "" && sentID != "" {
		scheduleDelete(s, m.ChannelID, sentID, botDelay)
	}
}

func fetchGuildFallback(s *discordgo.Session, guildID string) *discordgo.Guild {
	if g, err := s.State.Guild(guildID); err == nil && g != nil {
		return g
	}
	g, err := s.Guild(guildID)
	if err != nil || g == nil {
		return nil
	}
	if len(g.Channels) == 0 {
		if chs, err := s.GuildChannels(guildID); err == nil {
			g.Channels = chs
		}
	}
	if len(g.Members) == 0 {
		if mems, err := s.GuildMembers(guildID, "", 100); err == nil {
			g.Members = mems
		}
	}
	return g
}

func HandlePrefixCommand(s *discordgo.Session, m *discordgo.MessageCreate, store *database.Store, sec *security.Engine, cfg *config.Config) {
	if m.Author == nil || m.Author.Bot {
		return
	}

	isDM := m.GuildID == ""
	prefix := "!"
	var gCfg *database.GuildConfig
	if !isDM {
		for _, bUser := range store.Global.BlacklistedUsers {
			if m.Author.ID == bUser && m.Author.ID != cfg.BotOwnerID {
				return
			}
		}
		gCfg = store.GetGuild(m.GuildID)
		if strings.TrimSpace(gCfg.Prefix) != "" {
			prefix = gCfg.Prefix
		}
	}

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
				"**Owner Commands:**\n- `!genkey <days> <basic|ai>` • `!grantfriend <guild_id>`\n- `!grantowner <guild_id>` • `!revokekey <key|guild_id>`\n- `!setcfg <guild_id> <key> <val>` • `!status`\n- `!servers` • `!leaveserver` • `!purgeguilds` • `!guildinfo`\n- `!setprefix` • `!setplan` • `!setname` • `!setavatar` • `!setbanner` • `!broadcast` • `!cleardm`",
				ui.ColorGraphite,
			))
			return
		}

		_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildCustomerDMV2(cfg.PlanBasicPrice, cfg.PlanAIPrice, cfg.PaymentUPI, cfg.PaymentPayPal, cfg.BotOwnerID, cfg.DashboardURL))
		return
	}

	usedPrefix := ""
	if strings.HasPrefix(m.Content, prefix) {
		usedPrefix = prefix
	} else if prefix != "!" && strings.HasPrefix(m.Content, "!") {
		usedPrefix = "!"
	}

	if usedPrefix == "" {
		if s.State.User != nil && len(m.Mentions) > 0 && m.Mentions[0].ID == s.State.User.ID && len(strings.Fields(m.Content)) == 1 {
			guild := fetchGuildFallback(s, m.GuildID)
			guildOwner := ""
			if guild != nil {
				guildOwner = guild.OwnerID
			}
			if ok, _ := store.IsGuildLicensed(m.GuildID, guildOwner, cfg.BotOwnerID); ok {
				handleBotMentionVC(s, m, m.Author.ID == guildOwner)
			}
		}
		return
	}

	parts := strings.Fields(strings.TrimPrefix(m.Content, usedPrefix))
	if len(parts) == 0 {
		return
	}
	cmd := strings.ToLower(parts[0])
	args := parts[1:]

	guild := fetchGuildFallback(s, m.GuildID)
	guildName := "This Server"
	guildOwner := ""
	if guild != nil {
		guildName = guild.Name
		guildOwner = guild.OwnerID
	}
	isServerOwner := m.Author.ID == guildOwner && m.Author.ID != cfg.BotOwnerID

	if store.Global.MaintenanceMode && m.Author.ID != cfg.BotOwnerID {
		replyV2AutoDelete(s, m, ui.E("dw_settings")+" Maintenance Mode", "DARKWALL is undergoing maintenance by Developer **Error**.", ui.ColorGraphite, isServerOwner)
		return
	}

	if HandleOwnerPrefix(s, m, store, cfg.BotOwnerID, cmd, args) {
		return
	}

	if cmd == "help" || cmd == "h" || cmd == "commands" {
		sentID, _ := ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildHelpV2("home", m.Author.ID, cfg.BotOwnerID, store.Global.SupportInvite, cfg.DashboardURL))
		if isServerOwner {
			scheduleDelete(s, m.ChannelID, m.ID, 5*time.Minute)
			scheduleDelete(s, m.ChannelID, sentID, 5*time.Minute)
		}
		return
	}
	if cmd == "plans" || cmd == "buy" {
		sentID, _ := ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildPlansV2(cfg.PlanBasicPrice, cfg.PlanAIPrice, cfg.PaymentUPI, cfg.PaymentPayPal, cfg.BotOwnerID, cfg.DashboardURL))
		if isServerOwner {
			scheduleDelete(s, m.ChannelID, m.ID, 5*time.Minute)
			scheduleDelete(s, m.ChannelID, sentID, 5*time.Minute)
		}
		return
	}
	if cmd == "dashboard" || cmd == "dash" {
		if strings.TrimSpace(cfg.DashboardURL) != "" {
			replyV2AutoDelete(s, m, ui.E("dw_crown")+" DARKWALL Web Dashboard", fmt.Sprintf("[Open Web Control Panel](%s)", cfg.DashboardURL), ui.ColorGraphite, isServerOwner)
		} else {
			sentID, _ := ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildDashboardComingSoonV2(cfg.BotOwnerID))
			if isServerOwner {
				scheduleDelete(s, m.ChannelID, m.ID, 5*time.Minute)
				scheduleDelete(s, m.ChannelID, sentID, 5*time.Minute)
			}
		}
		return
	}

	if licensed, _ := store.IsGuildLicensed(m.GuildID, guildOwner, cfg.BotOwnerID); !licensed {
		sentID, _ := ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildLockedV2(guildName, cfg.BotOwnerID, store.Global.SupportInvite, cfg.DashboardURL))
		if isServerOwner {
			scheduleDelete(s, m.ChannelID, m.ID, 5*time.Minute)
			scheduleDelete(s, m.ChannelID, sentID, 5*time.Minute)
		}
		return
	}

	switch cmd {
	case "ping", "p":
		replyV2AutoDelete(s, m, ui.E("dw_dot")+" DARKWALL Latency", fmt.Sprintf("**Gateway Ping:** `%dms`\n**Engine:** Go Native Concurrency", s.HeartbeatLatency().Milliseconds()), ui.ColorGraphite, isServerOwner)
	case "serverinfo", "si":
		if gObj, err := s.Guild(m.GuildID); err == nil && gObj != nil {
			replyV2AutoDelete(s, m, ui.E("dw_logs")+" "+gObj.Name, fmt.Sprintf("**Owner:** <@%s>\n**Members:** `%d`\n**Roles:** `%d`\n**ID:** `%s`", gObj.OwnerID, gObj.MemberCount, len(gObj.Roles), gObj.ID), ui.ColorGraphite, isServerOwner)
		}
	case "userinfo", "ui":
		target := m.Author
		if len(m.Mentions) > 0 {
			target = m.Mentions[0]
		}
		created, _ := discordgo.SnowflakeTimestamp(target.ID)
		replyV2AutoDelete(s, m, ui.E("dw_bot")+" User Intel", fmt.Sprintf("**User:** <@%s> (`%s`)\n**Created:** <t:%d:R>", target.ID, target.ID, created.Unix()), ui.ColorGraphite, isServerOwner)
	case "avatar", "av":
		target := m.Author
		if len(m.Mentions) > 0 {
			target = m.Mentions[0]
		}
		replyV2AutoDelete(s, m, ui.E("dw_bot")+" "+target.Username+"'s Avatar", fmt.Sprintf("[Open Full Resolution Avatar](%s)", target.AvatarURL("1024")), ui.ColorGraphite, isServerOwner)
	case "admins", "adm":
		mems, err := s.GuildMembers(m.GuildID, "", 100)
		if err != nil && guild != nil {
			mems = guild.Members
		}
		var admins []string
		for _, mem := range mems {
			if mem.User == nil || mem.User.Bot {
				continue
			}
			perms, pErr := s.UserChannelPermissions(mem.User.ID, m.ChannelID)
			if pErr == nil && (perms&discordgo.PermissionAdministrator != 0 || mem.User.ID == guildOwner) {
				admins = append(admins, fmt.Sprintf("- <@%s>", mem.User.ID))
			}
		}
		if len(admins) == 0 {
			if guildOwner != "" {
				admins = []string{fmt.Sprintf("- <@%s> (Server Owner)", guildOwner)}
			} else {
				admins = []string{"No administrators found."}
			}
		}
		replyV2AutoDelete(s, m, ui.E("dw_shield")+" Server Administrators", strings.Join(admins, "\n"), ui.ColorGraphite, isServerOwner)
	case "clear", "cl":
		if !hasPerm(s, m.Author.ID, m.ChannelID, cfg.BotOwnerID, discordgo.PermissionManageMessages) {
			replyV2AutoDelete(s, m, ui.E("dw_block")+" Missing Permission", "You need **Manage Messages** permission to use `!clear`.", ui.ColorAlertRed, isServerOwner)
			return
		}
		amt := 10
		if len(args) > 0 {
			if n, err := strconv.Atoi(args[0]); err == nil && n >= 1 && n <= 100 {
				amt = n
			}
		}
		if msgs, err := s.ChannelMessages(m.ChannelID, amt, m.ID, "", ""); err == nil && len(msgs) > 0 {
			var ids []string
			for _, msg := range msgs {
				ids = append(ids, msg.ID)
			}
			if len(ids) == 1 {
				_ = s.ChannelMessageDelete(m.ChannelID, ids[0])
			} else {
				_ = s.ChannelMessagesBulkDelete(m.ChannelID, ids)
			}
			replyV2AutoDelete(s, m, ui.E("dw_shield")+" Messages Purged", fmt.Sprintf("Cleared `%d` messages.", len(ids)), ui.ColorEmerald, isServerOwner)
		}
	case "serverlock", "sl", "lockdown":
		if !hasPerm(s, m.Author.ID, m.ChannelID, cfg.BotOwnerID, discordgo.PermissionManageChannels) {
			replyV2AutoDelete(s, m, ui.E("dw_block")+" Missing Permission", "You need **Manage Channels** permission to lock the server.", ui.ColorAlertRed, isServerOwner)
			return
		}
		channels, err := s.GuildChannels(m.GuildID)
		if err == nil {
			for _, ch := range channels {
				if ch.Type == discordgo.ChannelTypeGuildText {
					_ = s.ChannelPermissionSet(ch.ID, m.GuildID, discordgo.PermissionOverwriteTypeRole, 0, discordgo.PermissionSendMessages)
				}
			}
		}
		replyV2AutoDelete(s, m, ui.E("dw_block")+" SERVER LOCKDOWN ACTIVATED", "All text channels locked.", ui.ColorAlertRed, isServerOwner)
	case "unlock", "ul", "serverunlock":
		if !hasPerm(s, m.Author.ID, m.ChannelID, cfg.BotOwnerID, discordgo.PermissionManageChannels) {
			replyV2AutoDelete(s, m, ui.E("dw_block")+" Missing Permission", "You need **Manage Channels** permission to unlock the server.", ui.ColorAlertRed, isServerOwner)
			return
		}
		channels, err := s.GuildChannels(m.GuildID)
		if err == nil {
			for _, ch := range channels {
				if ch.Type == discordgo.ChannelTypeGuildText {
					_ = s.ChannelPermissionSet(ch.ID, m.GuildID, discordgo.PermissionOverwriteTypeRole, discordgo.PermissionSendMessages, 0)
				}
			}
		}
		replyV2AutoDelete(s, m, ui.E("dw_shield")+" SERVER UNLOCKED", "Channel messaging permissions restored.", ui.ColorEmerald, isServerOwner)
	case "muteall", "ma":
		massVoiceModify(s, m, cfg.BotOwnerID, true, true, false, false, isServerOwner)
	case "unmuteall", "uma":
		massVoiceModify(s, m, cfg.BotOwnerID, true, false, false, false, isServerOwner)
	case "deafenall", "da":
		massVoiceModify(s, m, cfg.BotOwnerID, false, false, true, true, isServerOwner)
	case "undeafenall", "uda":
		massVoiceModify(s, m, cfg.BotOwnerID, false, false, true, false, isServerOwner)
	case "mutevc", "mvc":
		singleVoiceModify(s, m, cfg.BotOwnerID, true, true, false, false, isServerOwner)
	case "unmutevc", "umv":
		singleVoiceModify(s, m, cfg.BotOwnerID, true, false, false, false, isServerOwner)
	case "deafenvc", "dvc":
		singleVoiceModify(s, m, cfg.BotOwnerID, false, false, true, true, isServerOwner)
	case "undeafenvc", "udv":
		singleVoiceModify(s, m, cfg.BotOwnerID, false, false, true, false, isServerOwner)
	case "disconnectall", "dca":
		massVoiceDisconnect(s, m, cfg.BotOwnerID, true, isServerOwner)
	case "disconnectvc", "dvv":
		massVoiceDisconnect(s, m, cfg.BotOwnerID, false, isServerOwner)
	case "moveall", "mva":
		if len(args) > 0 {
			massVoiceMove(s, m, cfg.BotOwnerID, args[0], true, isServerOwner)
		} else {
			replyV2AutoDelete(s, m, ui.E("dw_bot")+" Usage", "`!moveall <channel_id>`", ui.ColorGraphite, isServerOwner)
		}
	case "movevc", "mvv":
		if len(args) > 0 {
			massVoiceMove(s, m, cfg.BotOwnerID, args[0], false, isServerOwner)
		} else {
			replyV2AutoDelete(s, m, ui.E("dw_bot")+" Usage", "`!movevc <channel_id>`", ui.ColorGraphite, isServerOwner)
		}
	case "vcinfo", "vci", "vcstatus", "vcs":
		if guild != nil {
			replyV2AutoDelete(s, m, ui.E("dw_bot")+" Voice Telemetry", fmt.Sprintf("**Active Voice Users:** `%d`", len(guild.VoiceStates)), ui.ColorGraphite, isServerOwner)
		}
	}
}

func hasPerm(s *discordgo.Session, userID, channelID, ownerID string, perm int64) bool {
	if userID == ownerID {
		return true
	}
	if gObj, err := s.State.Guild(s.State.User.ID); err == nil && gObj != nil && gObj.OwnerID == userID {
		return true
	}
	p, err := s.UserChannelPermissions(userID, channelID)
	return err == nil && (p&perm != 0 || p&discordgo.PermissionAdministrator != 0)
}

func findUserVC(guild *discordgo.Guild, userID string) string {
	if guild == nil {
		return ""
	}
	for _, vs := range guild.VoiceStates {
		if vs.UserID == userID {
			return vs.ChannelID
		}
	}
	return ""
}

func handleBotMentionVC(s *discordgo.Session, m *discordgo.MessageCreate, isServerOwner bool) {
	guild := fetchGuildFallback(s, m.GuildID)
	if guild == nil {
		return
	}
	if findUserVC(guild, s.State.User.ID) != "" {
		if vc, ok := s.VoiceConnections[m.GuildID]; ok {
			_ = vc.Disconnect()
		}
		replyV2AutoDelete(s, m, ui.E("dw_bot")+" Disconnected", "Left the voice channel.", ui.ColorGraphite, isServerOwner)
		return
	}
	if userVC := findUserVC(guild, m.Author.ID); userVC != "" {
		_, _ = s.ChannelVoiceJoin(m.GuildID, userVC, false, true)
		replyV2AutoDelete(s, m, ui.E("dw_bot")+" Connected", fmt.Sprintf("Joined <#%s>.", userVC), ui.ColorGraphite, isServerOwner)
	}
}

func massVoiceModify(s *discordgo.Session, m *discordgo.MessageCreate, ownerID string, setMute, muteVal, setDeaf, deafVal, isServerOwner bool) {
	if !hasPerm(s, m.Author.ID, m.ChannelID, ownerID, discordgo.PermissionVoiceMuteMembers) {
		replyV2AutoDelete(s, m, ui.E("dw_block")+" Missing Permission", "You need **Mute Members** permission.", ui.ColorAlertRed, isServerOwner)
		return
	}
	guild := fetchGuildFallback(s, m.GuildID)
	if guild == nil {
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
	replyV2AutoDelete(s, m, ui.E("dw_bot")+" Server-Wide Voice Action", fmt.Sprintf("Updated voice state for `%d` members.", count), ui.ColorGraphite, isServerOwner)
}

func singleVoiceModify(s *discordgo.Session, m *discordgo.MessageCreate, ownerID string, setMute, muteVal, setDeaf, deafVal, isServerOwner bool) {
	if !hasPerm(s, m.Author.ID, m.ChannelID, ownerID, discordgo.PermissionVoiceMuteMembers) {
		replyV2AutoDelete(s, m, ui.E("dw_block")+" Missing Permission", "You need **Mute Members** permission.", ui.ColorAlertRed, isServerOwner)
		return
	}
	guild := fetchGuildFallback(s, m.GuildID)
	if guild == nil {
		return
	}
	targetVC := findUserVC(guild, m.Author.ID)
	if targetVC == "" {
		replyV2AutoDelete(s, m, ui.E("dw_block")+" Not in Voice", "Join a voice channel first.", ui.ColorAlertRed, isServerOwner)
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
	replyV2AutoDelete(s, m, ui.E("dw_bot")+" VC Action Executed", fmt.Sprintf("Updated `%d` members in <#%s>.", count, targetVC), ui.ColorGraphite, isServerOwner)
}

func massVoiceDisconnect(s *discordgo.Session, m *discordgo.MessageCreate, ownerID string, allServer, isServerOwner bool) {
	if !hasPerm(s, m.Author.ID, m.ChannelID, ownerID, discordgo.PermissionVoiceMoveMembers) {
		replyV2AutoDelete(s, m, ui.E("dw_block")+" Missing Permission", "You need **Move Members** permission.", ui.ColorAlertRed, isServerOwner)
		return
	}
	guild := fetchGuildFallback(s, m.GuildID)
	if guild == nil {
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
	replyV2AutoDelete(s, m, ui.E("dw_bot")+" Voice Disconnect", fmt.Sprintf("Disconnected `%d` members.", count), ui.ColorGraphite, isServerOwner)
}

func massVoiceMove(s *discordgo.Session, m *discordgo.MessageCreate, ownerID, destChannelID string, allServer, isServerOwner bool) {
	if !hasPerm(s, m.Author.ID, m.ChannelID, ownerID, discordgo.PermissionVoiceMoveMembers) {
		replyV2AutoDelete(s, m, ui.E("dw_block")+" Missing Permission", "You need **Move Members** permission.", ui.ColorAlertRed, isServerOwner)
		return
	}
	destChannelID = strings.Trim(destChannelID, "<#>")
	guild := fetchGuildFallback(s, m.GuildID)
	if guild == nil {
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
	replyV2AutoDelete(s, m, ui.E("dw_bot")+" Voice Move", fmt.Sprintf("Moved `%d` members to <#%s>.", count, destChannelID), ui.ColorGraphite, isServerOwner)
}
