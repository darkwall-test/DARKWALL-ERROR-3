package commands

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"darkwall-security-bot/internal/database"
	"darkwall-security-bot/internal/ui"

	"github.com/bwmarrin/discordgo"
)

func HandleOwnerPrefix(s *discordgo.Session, m *discordgo.MessageCreate, store *database.Store, ownerID, cmd string, args []string) bool {
	if m.Author.ID != ownerID {
		return false
	}

	switch cmd {
	case "cleardm", "cdm":
		if m.GuildID != "" {
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(
				ui.E("dw_shield")+" Use In Bot DM",
				"Run `!cleardm` inside **DARKWALL's Direct Message** to clear bot messages from your DM.",
				ui.ColorGraphite,
			))
			return true
		}
		msgs, err := s.ChannelMessages(m.ChannelID, 100, "", "", "")
		if err != nil {
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(
				ui.E("dw_block")+" Clear DM Failed",
				"Could not read DM history: "+err.Error(),
				ui.ColorAlertRed,
			))
			return true
		}
		deleted := 0
		for _, msg := range msgs {
			if msg.Author != nil && s.State.User != nil && msg.Author.ID == s.State.User.ID {
				if err := s.ChannelMessageDelete(m.ChannelID, msg.ID); err == nil {
					deleted++
				}
			}
		}
		_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(
			ui.E("dw_shield")+" DM Cleared",
			fmt.Sprintf("Cleared `%d` bot messages from this DM.", deleted),
			ui.ColorEmerald,
		))
		return true

	case "genkey":
		days := 30
		plan := "basic"
		if len(args) >= 1 {
			if d, err := strconv.Atoi(args[0]); err == nil && d > 0 {
				days = d
			}
		}
		if len(args) >= 2 {
			plan = strings.ToLower(args[1])
		}
		key := store.GenerateLicenseKey(days, plan)
		planLabel := "BOT ONLY"
		extraNote := "Customer redeems with: `/redeem key:" + key + "`"
		if plan == "ai" {
			planLabel = "BOT + AI"
			extraNote = "Send this license key + your created Groq/Gemini API key.\nCustomer redeems with: `/redeem key:" + key + " apikey:<API_KEY>`"
		}
		desc := fmt.Sprintf("**Key:** `%s`\n**Plan:** `%s`\n**Duration:** `%d Days`\n\n%s", key, planLabel, days, extraNote)
		_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_shield")+" License Key Generated", desc, ui.ColorGraphite))
		return true

	case "grantfriend":
		if len(args) < 1 {
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_bot")+" Usage", "`!grantfriend <guild_id> [days]`", ui.ColorGraphite))
			return true
		}
		targetGuild := args[0]
		days := 365
		if len(args) >= 2 {
			if d, err := strconv.Atoi(args[1]); err == nil && d > 0 {
				days = d
			}
		}
		g := store.GetGuild(targetGuild)
		g.PlanTier = "friend"
		g.LicenseExpiresAt = time.Now().Add(time.Duration(days) * 24 * time.Hour)
		store.SaveGuild(g)
		desc := fmt.Sprintf("Guild `%s` unlocked on **Friend BYOK Pass** for `%d` days.\nThey can add their own free Groq/Gemini key using `/setapikey`.", targetGuild, days)
		_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_bot")+" Friend Free Pass Granted", desc, ui.ColorEmerald))
		return true

	case "grantowner":
		targetGuild := m.GuildID
		if len(args) >= 1 {
			targetGuild = args[0]
		}
		if targetGuild == "" {
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_crown")+" Usage", "`!grantowner <guild_id>`", ui.ColorGraphite))
			return true
		}
		g := store.GetGuild(targetGuild)
		g.PlanTier = "owner"
		store.SaveGuild(g)
		_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_crown")+" Unrestricted Owner Tier Activated", fmt.Sprintf("Guild `%s` now has **Owner Tier**.", targetGuild), ui.ColorGraphite))
		return true

	case "revokekey":
		if len(args) < 1 {
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_block")+" Usage", "`!revokekey <license_key_or_guild_id>`", ui.ColorGraphite))
			return true
		}
		target := strings.TrimSpace(args[0])
		if strings.HasPrefix(strings.ToUpper(target), "DW-") {
			if store.Pool != nil {
				_, _ = store.Pool.Exec(context.Background(), `UPDATE license_keys SET revoked=TRUE WHERE license_key=$1`, strings.ToUpper(target))
			}
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_block")+" Key Revoked", "Revoked license key `"+strings.ToUpper(target)+"`.", ui.ColorGraphite))
		} else {
			g := store.GetGuild(target)
			g.PlanTier = "locked"
			g.CustomAIAPIKey = ""
			store.SaveGuild(g)
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_block")+" Server Locked", "Locked server `"+target+"`.", ui.ColorGraphite))
		}
		return true

	case "status", "st":
		handleStatusCmd(s, m, store, args)
		return true

	case "setcfg", "editcfg", "cfg":
		if len(args) < 3 {
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(
				ui.E("dw_settings")+" Bot Owner Full Config Editor",
				"**Usage:** `!setcfg <guild_id> <setting> <value>`\n\n"+
					"**Channels & Roles:**\n"+
					"- `welcome` • `goodbye` • `invites` • `logs` • `afk` • `tempvc` • `statusch`\n"+
					"- `commonrole` • `verifyrole` • `adminrole` • `staffrole` • `ticketcat`\n\n"+
					"**Shields (`on` / `off`):**\n"+
					"- `antinuke` • `raid` • `spam` • `badwords` • `aimode` • `botshield` • `url` • `attach` • `webhook` • `invite` • `hierarchy` • `verify`\n\n"+
					"**Values & Limits:**\n"+
					"- `prefix <symbol>` • `plan <locked|basic|ai|friend|owner>` • `ratelimit <relaxed|normal|strict>`\n"+
					"- `banlimit <n>` • `kicklimit <n>` • `timeoutlimit <n>` • `nickprefix <text>` • `nicksuffix <text>` • `resetpw <true>`",
				ui.ColorGraphite,
			))
			return true
		}
		gid := args[0]
		key := strings.ToLower(args[1])
		rawVal := strings.Join(args[2:], " ")
		cleanID := strings.Trim(args[2], "<#&@>")
		boolVal := strings.ToLower(args[2]) == "on" || strings.ToLower(args[2]) == "true" || args[2] == "1"
		intVal, _ := strconv.Atoi(args[2])

		g := store.GetGuild(gid)
		switch key {
		case "welcome":
			g.WelcomeChannel = cleanID
		case "goodbye":
			g.GoodbyeChannel = cleanID
		case "invites":
			g.InviteTrackingChannel = cleanID
		case "logs":
			g.ServerLogChannel, g.MsgLogChannel, g.BanLogChannel, g.RoleLogChannel, g.VCLogChannel = cleanID, cleanID, cleanID, cleanID, cleanID
		case "afk":
			g.AFKChannel = cleanID
		case "tempvc":
			g.TempVCTrigger = cleanID
		case "statusch":
			g.ChannelStatusChannel = cleanID
		case "commonrole":
			g.CommonRole = cleanID
		case "verifyrole":
			g.VerifiedRole = cleanID
		case "adminrole":
			g.AdminApprovalRole = cleanID
		case "staffrole":
			g.TicketStaffRole = cleanID
		case "ticketcat":
			g.TicketCategory = cleanID
		case "antinuke":
			g.SecAntiNuke = boolVal
		case "raid":
			g.SecRaidProtection = boolVal
		case "spam":
			g.SecSpamProtection = boolVal
		case "badwords":
			g.SecBadWords = boolVal
		case "aimode":
			g.SecBadWordsAI = boolVal
		case "botshield":
			g.SecBotProtection = boolVal
		case "url":
			g.SecURLProtection = boolVal
		case "attach":
			g.SecAttachmentProtection = boolVal
		case "webhook":
			g.SecWebhookProtection = boolVal
		case "invite":
			g.SecInviteProtection = boolVal
		case "hierarchy":
			g.SecHierarchyShield = boolVal
		case "verify":
			g.SecVerification = boolVal
		case "dragme":
			g.DragMeEnabled = boolVal
		case "mentiondm":
			g.MentionDM = boolVal
		case "prefix":
			g.Prefix = args[2]
		case "plan":
			g.PlanTier = strings.ToLower(args[2])
		case "ratelimit":
			g.RateLimitMode = strings.ToLower(args[2])
		case "banlimit":
			if intVal > 0 {
				g.DailyBanLimit = intVal
			}
		case "kicklimit":
			if intVal > 0 {
				g.DailyKickLimit = intVal
			}
		case "timeoutlimit":
			if intVal > 0 {
				g.DailyTimeoutLimit = intVal
			}
		case "nickprefix":
			g.NickPrefix = rawVal
		case "nicksuffix":
			g.NickSuffix = rawVal
		case "officialinvite":
			g.OfficialInvite = args[2]
		case "apikey":
			g.CustomAIAPIKey = args[2]
		case "resetpw":
			g.PasswordHash = ""
			g.FailedAttempts = 0
		default:
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_block")+" Unknown Setting", "Unsupported setting key `"+key+"`.", ui.ColorAlertRed))
			return true
		}
		store.SaveGuild(g)
		_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_shield")+" Config Updated", fmt.Sprintf("Guild `%s` -> `%s` updated to `%s`.", gid, key, rawVal), ui.ColorEmerald))
		return true

	case "setprefix":
		if len(args) >= 2 {
			g := store.GetGuild(args[0])
			g.Prefix = args[1]
			store.SaveGuild(g)
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_settings")+" Prefix Updated", fmt.Sprintf("Prefix for `%s` set to `%s`.", args[0], args[1]), ui.ColorEmerald))
		}
		return true

	case "setplan":
		if len(args) >= 2 {
			g := store.GetGuild(args[0])
			g.PlanTier = strings.ToLower(args[1])
			store.SaveGuild(g)
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_crown")+" Plan Updated", fmt.Sprintf("Plan for `%s` set to `%s`.", args[0], strings.ToUpper(g.PlanTier)), ui.ColorEmerald))
		}
		return true

	case "setname":
		if len(args) >= 1 {
			newName := strings.Join(args, " ")
			if _, err := s.UserUpdate(newName, ""); err == nil {
				_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_crown")+" Bot Username Updated", "Updated bot username to **"+newName+"**.", ui.ColorEmerald))
			}
		}
		return true

	case "setavatar":
		if len(args) < 1 {
			return true
		}
		if imgData, err := fetchImageAsBase64(args[0]); err == nil {
			if _, err := s.UserUpdate("", imgData); err == nil {
				_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_crown")+" Bot Avatar Updated", "DARKWALL profile picture updated.", ui.ColorGraphite))
			}
		}
		return true

	case "setbanner":
		if len(args) < 1 {
			return true
		}
		if imgData, err := fetchImageAsBase64(args[0]); err == nil {
			if err := patchBotBanner(s.Token, imgData); err == nil {
				_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_crown")+" Bot Banner Updated", "DARKWALL profile banner updated.", ui.ColorGraphite))
			}
		}
		return true

	case "antinukepass", "anp":
		targetGuild := m.GuildID
		if len(args) > 0 {
			targetGuild = args[0]
		}
		if targetGuild == "" {
			return true
		}
		store.Global.AntiNukeBypassGuilds = append(store.Global.AntiNukeBypassGuilds, targetGuild)
		store.SaveGlobalConfig()
		_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_shield")+" Anti-Nuke Pass Granted", fmt.Sprintf("Guild `%s` unlocked.", targetGuild), ui.ColorGraphite))
		return true

	case "servers", "guilds":
		var lines []string
		for i, g := range s.State.Guilds {
			gc := store.GetGuild(g.ID)
			lines = append(lines, fmt.Sprintf("`%d.` **%s** (`%s`) — `%d` mems | Plan: `%s`", i+1, g.Name, g.ID, g.MemberCount, strings.ToUpper(gc.PlanTier)))
			if i >= 29 {
				break
			}
		}
		if len(lines) == 0 {
			lines = []string{"Not connected to any servers yet."}
		}
		_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(fmt.Sprintf("%s Connected Servers (%d)", ui.E("dw_crown"), len(s.State.Guilds)), strings.Join(lines, "\n"), ui.ColorGraphite))
		return true

	case "guildinfo", "gi":
		if len(args) >= 1 {
			gid := args[0]
			gObj, err := s.Guild(gid)
			gc := store.GetGuild(gid)
			if err == nil {
				desc := fmt.Sprintf("**Name:** %s (`%s`)\n**Owner:** <@%s> (`%s`)\n**Members:** `%d` | **Roles:** `%d`\n**Plan:** `%s` | **Prefix:** `%s`\n**Anti-Nuke:** `%v` | **AI Mode:** `%v`",
					gObj.Name, gObj.ID, gObj.OwnerID, gObj.OwnerID, gObj.MemberCount, len(gObj.Roles), strings.ToUpper(gc.PlanTier), gc.Prefix, gc.SecAntiNuke, gc.SecBadWordsAI)
				_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_logs")+" Server Inspection", desc, ui.ColorGraphite))
			}
		}
		return true

	case "leaveserver", "removeserver", "rs", "leaveguild":
		if len(args) == 0 {
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(
				ui.E("dw_off")+" Server Removal Controls",
				"**Commands:**\n"+
					"- `!removeserver <guild_id1> [guild_id2 ...]` — leave one or multiple servers\n"+
					"- `!banishserver <guild_id>` — leave & permanently blacklist a server\n"+
					"- `!purgeguilds unlocked` — leave all servers without an active license\n"+
					"- `!purgeguilds small <min_members>` — leave servers below `<min_members>`",
				ui.ColorGraphite,
			))
			return true
		}
		var left []string
		for _, gid := range args {
			gName := gid
			if gObj, err := s.State.Guild(gid); err == nil {
				gName = fmt.Sprintf("%s (`%s`)", gObj.Name, gid)
			}
			if err := s.GuildLeave(gid); err == nil {
				left = append(left, gName)
			}
		}
		_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_off")+" Removed From Servers", fmt.Sprintf("Left `%d` server(s):\n- %s", len(left), strings.Join(left, "\n- ")), ui.ColorGraphite))
		return true

	case "banishserver", "bs":
		if len(args) >= 1 {
			gid := args[0]
			store.Global.BlacklistedGuilds = append(store.Global.BlacklistedGuilds, gid)
			store.SaveGlobalConfig()
			_ = s.GuildLeave(gid)
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_block")+" Server Banished", "Left and permanently blacklisted guild `"+gid+"`.", ui.ColorAlertRed))
		}
		return true

	case "purgeguilds", "pg":
		if len(args) == 0 {
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_off")+" Usage", "`!purgeguilds unlocked` or `!purgeguilds small <min_members>`", ui.ColorGraphite))
			return true
		}
		mode := strings.ToLower(args[0])
		removed := 0
		for _, g := range s.State.Guilds {
			if g.OwnerID == ownerID {
				continue
			}
			licensed, _ := store.IsGuildLicensed(g.ID, g.OwnerID, ownerID)
			if mode == "unlocked" && !licensed {
				if err := s.GuildLeave(g.ID); err == nil {
					removed++
				}
			} else if mode == "small" && len(args) >= 2 {
				if minM, err := strconv.Atoi(args[1]); err == nil && g.MemberCount < minM && !licensed {
					if err := s.GuildLeave(g.ID); err == nil {
						removed++
					}
				}
			}
		}
		_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_shield")+" Guild Purge Complete", fmt.Sprintf("Removed DARKWALL from `%d` server(s).", removed), ui.ColorEmerald))
		return true

	case "broadcast", "bc":
		if len(args) >= 1 {
			msgText := strings.Join(args, " ")
			sent := 0
			for _, g := range s.State.Guilds {
				gc := store.GetGuild(g.ID)
				if gc.ServerLogChannel != "" {
					if _, err := ui.SendV2ChannelMessage(s.Token, gc.ServerLogChannel, ui.BuildStatusCardV2(ui.E("dw_crown")+" DARKWALL Announcement", msgText, ui.ColorGraphite)); err == nil {
						sent++
					}
				}
			}
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_check")+" Broadcast Sent", fmt.Sprintf("Delivered announcement to `%d` servers.", sent), ui.ColorEmerald))
		}
		return true

	case "blacklist":
		if len(args) >= 2 {
			if args[0] == "guild" {
				store.Global.BlacklistedGuilds = append(store.Global.BlacklistedGuilds, args[1])
				_ = s.GuildLeave(args[1])
			} else {
				store.Global.BlacklistedUsers = append(store.Global.BlacklistedUsers, args[1])
			}
			store.SaveGlobalConfig()
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_block")+" Blacklisted", "Added `"+args[1]+"` to blacklist.", ui.ColorGraphite))
		}
		return true

	case "maintenance":
		if len(args) >= 1 {
			store.Global.MaintenanceMode = strings.ToLower(args[0]) == "on"
			store.SaveGlobalConfig()
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_settings")+" Maintenance", fmt.Sprintf("Maintenance mode: `%v`", store.Global.MaintenanceMode), ui.ColorGraphite))
		}
		return true

	case "setlink", "lk":
		if len(args) >= 2 {
			if args[0] == "support" {
				store.Global.SupportInvite = args[1]
			} else {
				store.Global.BotInvite = args[1]
			}
			store.SaveGlobalConfig()
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_link")+" Link Updated", "Saved `"+args[0]+"` invite link.", ui.ColorGraphite))
		}
		return true
	}

	return false
}

func patchBotBanner(token, bannerDataURI string) error {
	payload, _ := json.Marshal(map[string]string{"banner": bannerDataURI})
	req, err := http.NewRequest("PATCH", "https://discord.com/api/v10/users/@me", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}

func handleStatusCmd(s *discordgo.Session, m *discordgo.MessageCreate, store *database.Store, args []string) {
	if len(args) == 0 || strings.ToLower(args[0]) == "list" {
		var lines []string
		for i, st := range store.Global.Statuses {
			lines = append(lines, fmt.Sprintf("`%d.` %s `%s`", i+1, st.Emoji, st.Text))
		}
		pres := store.Global.StatusPresence
		if pres == "" {
			pres = "dnd"
		}
		lines = append(lines, fmt.Sprintf("\n**Presence:** `%s` | **Interval:** `%ds`\n- `!status add <emoji> <text>`\n- `!status remove <num>`\n- `!status interval <seconds>`\n- `!status presence <online|dnd|idle|invisible>`\n- `!status clear`", pres, store.Global.StatusIntervalSec))
		_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_crown")+" DARKWALL Status Controller", strings.Join(lines, "\n"), ui.ColorGraphite))
		return
	}
	switch strings.ToLower(args[0]) {
	case "add":
		if len(args) >= 3 {
			store.Global.Statuses = append(store.Global.Statuses, database.StatusItem{Emoji: args[1], Text: strings.Join(args[2:], " ")})
			store.SaveGlobalConfig()
			_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_crown")+" Status Added", "Added to status rotation.", ui.ColorEmerald))
		}
	case "remove", "del":
		if len(args) >= 2 {
			if idx, err := strconv.Atoi(args[1]); err == nil && idx >= 1 && idx <= len(store.Global.Statuses) {
				store.Global.Statuses = append(store.Global.Statuses[:idx-1], store.Global.Statuses[idx:]...)
				store.SaveGlobalConfig()
				_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_crown")+" Status Removed", "Removed status #"+args[1]+".", ui.ColorGraphite))
			}
		}
	case "clear":
		store.Global.Statuses = nil
		store.SaveGlobalConfig()
		_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_off")+" Status Cleared", "Cleared all rotating statuses.", ui.ColorGraphite))
	case "presence":
		if len(args) >= 2 {
			p := strings.ToLower(args[1])
			if p == "online" || p == "dnd" || p == "idle" || p == "invisible" {
				store.Global.StatusPresence = p
				store.SaveGlobalConfig()
				_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_crown")+" Presence Updated", "Bot status presence set to `"+p+"`.", ui.ColorEmerald))
			}
		}
	case "interval":
		if len(args) >= 2 {
			if sec, err := strconv.Atoi(args[1]); err == nil && sec >= 5 {
				store.Global.StatusIntervalSec = sec
				store.SaveGlobalConfig()
				_, _ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_clock")+" Interval Updated", fmt.Sprintf("Status rotation interval set to `%ds`.", sec), ui.ColorEmerald))
			}
		}
	}
}

func fetchImageAsBase64(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	buf.WriteString("data:" + http.DetectContentType(data) + ";base64,")
	buf.WriteString(base64.StdEncoding.EncodeToString(data))
	return buf.String(), nil
}
