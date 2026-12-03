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
		_ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_shield")+" License Key Generated", desc, ui.ColorGraphite))
		return true

	case "grantfriend":
		if len(args) < 1 {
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
		_ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_bot")+" Friend Free Pass Granted", desc, ui.ColorEmerald))
		return true

	case "grantowner":
		targetGuild := m.GuildID
		if len(args) >= 1 {
			targetGuild = args[0]
		}
		g := store.GetGuild(targetGuild)
		g.PlanTier = "owner"
		store.SaveGuild(g)
		_ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_crown")+" Unrestricted Owner Tier Activated", fmt.Sprintf("Guild `%s` now has **Owner Tier**.", targetGuild), ui.ColorGraphite))
		return true

	case "revokekey":
		if len(args) < 1 {
			return true
		}
		target := strings.TrimSpace(args[0])
		if strings.HasPrefix(strings.ToUpper(target), "DW-") {
			if store.Pool != nil {
				_, _ = store.Pool.Exec(context.Background(), `UPDATE license_keys SET revoked=TRUE WHERE license_key=$1`, strings.ToUpper(target))
			}
			_, _ = s.ChannelMessageSend(m.ChannelID, "Revoked license key `"+strings.ToUpper(target)+"`")
		} else {
			g := store.GetGuild(target)
			g.PlanTier = "locked"
			g.CustomAIAPIKey = ""
			store.SaveGuild(g)
			_, _ = s.ChannelMessageSend(m.ChannelID, "Locked server `"+target+"`")
		}
		return true

	case "status":
		handleStatusCmd(s, m, store, args)
		return true

	case "setavatar":
		if len(args) < 1 {
			return true
		}
		if imgData, err := fetchImageAsBase64(args[0]); err == nil {
			if _, err := s.UserUpdate("", imgData); err == nil {
				_ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_crown")+" Bot Avatar Updated", "DARKWALL profile picture updated.", ui.ColorGraphite))
			}
		}
		return true

	case "setbanner":
		if len(args) < 1 {
			return true
		}
		if imgData, err := fetchImageAsBase64(args[0]); err == nil {
			if err := patchBotBanner(s.Token, imgData); err == nil {
				_ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_crown")+" Bot Banner Updated", "DARKWALL profile banner updated.", ui.ColorGraphite))
			}
		}
		return true

	case "antinukepass", "anp":
		targetGuild := m.GuildID
		if len(args) > 0 {
			targetGuild = args[0]
		}
		store.Global.AntiNukeBypassGuilds = append(store.Global.AntiNukeBypassGuilds, targetGuild)
		store.SaveGlobalConfig()
		_ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_shield")+" Anti-Nuke Pass Granted", fmt.Sprintf("Guild `%s` unlocked.", targetGuild), ui.ColorGraphite))
		return true

	case "servers":
		var lines []string
		for i, g := range s.State.Guilds {
			gc := store.GetGuild(g.ID)
			lines = append(lines, fmt.Sprintf("`%d.` **%s** (`%s`) — `%d` mems | Plan: `%s`", i+1, g.Name, g.ID, g.MemberCount, strings.ToUpper(gc.PlanTier)))
			if i >= 24 {
				break
			}
		}
		_ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(fmt.Sprintf("%s Connected Servers (%d)", ui.E("dw_crown"), len(s.State.Guilds)), strings.Join(lines, "\n"), ui.ColorGraphite))
		return true

	case "leaveserver":
		if len(args) >= 1 {
			_ = s.GuildLeave(args[0])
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
		}
		return true

	case "maintenance":
		if len(args) >= 1 {
			store.Global.MaintenanceMode = strings.ToLower(args[0]) == "on"
			store.SaveGlobalConfig()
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
	if len(args) == 0 || args[0] == "list" {
		var lines []string
		for i, st := range store.Global.Statuses {
			lines = append(lines, fmt.Sprintf("`%d.` %s `%s`", i+1, st.Emoji, st.Text))
		}
		lines = append(lines, fmt.Sprintf("\n**Interval:** `%ds` | `!status add <emoji> <text>` | `!status remove <num>` | `!status interval <sec>`", store.Global.StatusIntervalSec))
		_ = ui.SendV2ChannelMessage(s.Token, m.ChannelID, ui.BuildStatusCardV2(ui.E("dw_crown")+" DARKWALL Status Rotation", strings.Join(lines, "\n"), ui.ColorGraphite))
		return
	}
	switch strings.ToLower(args[0]) {
	case "add":
		if len(args) >= 3 {
			store.Global.Statuses = append(store.Global.Statuses, database.StatusItem{Emoji: args[1], Text: strings.Join(args[2:], " ")})
			store.SaveGlobalConfig()
		}
	case "remove", "del":
		if len(args) >= 2 {
			if idx, err := strconv.Atoi(args[1]); err == nil && idx >= 1 && idx <= len(store.Global.Statuses) {
				store.Global.Statuses = append(store.Global.Statuses[:idx-1], store.Global.Statuses[idx:]...)
				store.SaveGlobalConfig()
			}
		}
	case "interval":
		if len(args) >= 2 {
			if sec, err := strconv.Atoi(args[1]); err == nil && sec >= 5 {
				store.Global.StatusIntervalSec = sec
				store.SaveGlobalConfig()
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
