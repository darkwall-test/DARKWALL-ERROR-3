package ui

import (
	"fmt"
	"strings"

	"darkwall-security-bot/internal/database"
)

func capFirst(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func IconPrefix(name string) string {
	if ic := E(name); ic != "" {
		return ic + " "
	}
	return ""
}

func iconPrefix(name string) string {
	if ic := E(name); ic != "" {
		return ic + " "
	}
	return ""
}

func HeaderLine(sub string) string {
	return fmt.Sprintf("-# %s**DARKWALL • %s**", iconPrefix("dw_shield"), strings.ToUpper(sub))
}

func BuildSecurityCenterV2(g *database.GuildConfig, planTier, dashURL string) []interface{} {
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

	stateLine := func(on bool, detail string) string {
		if on {
			return fmt.Sprintf("%s**Enabled** • %s", iconPrefix("dw_dot"), detail)
		}
		return fmt.Sprintf("%sDisabled • %s", iconPrefix("dw_off"), detail)
	}

	aiState := "AI Off"
	if g.SecBadWordsAI {
		aiState = "AI On"
	}

	headerBlock := fmt.Sprintf("%s\n## %sObsidian Aegis • Security Center\nSealed by the server password • checked on every action • Plan: `%s`\n**%d of 11 protections are on.**\nPress %sbeside a protection to configure (green = armed).",
		HeaderLine("SECURITY"), iconPrefix("dw_shield"), strings.ToUpper(planTier), armed, iconPrefix("dw_settings"))

	items := []interface{}{
		Text(headerBlock),
		Sep(true),
		Section(fmt.Sprintf("%s**Bad Words Protection**\n%s", iconPrefix("dw_block"), stateLine(g.SecBadWords, fmt.Sprintf("%d words • %s", len(g.BadWordsList), aiState))), GearBtn("sec_open_badwords", g.SecBadWords)),
		Section(fmt.Sprintf("%s**Bot Protection**\n%s", iconPrefix("dw_bot"), stateLine(g.SecBotProtection, fmt.Sprintf("%d allowed bots", len(g.AllowedBots)))), GearBtn("sec_open_bot", g.SecBotProtection)),
		Section(fmt.Sprintf("%s**URL Protection**\n%s", iconPrefix("dw_link"), stateLine(g.SecURLProtection, fmt.Sprintf("%d allowed channels", len(g.AllowedURLChannels)))), GearBtn("sec_open_url", g.SecURLProtection)),
		Section(fmt.Sprintf("%s**Attachment Protection**\n%s", iconPrefix("dw_logs"), stateLine(g.SecAttachmentProtection, fmt.Sprintf("%d allowed channels", len(g.AllowedAttachChannels)))), GearBtn("sec_open_attach", g.SecAttachmentProtection)),
		Section(fmt.Sprintf("%s**Spam Protection**\n%s", iconPrefix("dw_clock"), stateLine(g.SecSpamProtection, fmt.Sprintf("%dm timeout", g.SpamTimeoutMin))), GearBtn("sec_open_spam", g.SecSpamProtection)),
		Section(fmt.Sprintf("%s**Webhook Protection**\n%s", iconPrefix("dw_shield"), stateLine(g.SecWebhookProtection, fmt.Sprintf("%d allowed webhooks", len(g.AllowedWebhooks)))), GearBtn("sec_open_webhook", g.SecWebhookProtection)),
		Section(fmt.Sprintf("%s**Invite Protection**\n%s", iconPrefix("dw_block"), stateLine(g.SecInviteProtection, fmt.Sprintf("%d allowed users", len(g.AllowedInviteUsers)))), GearBtn("sec_open_invite", g.SecInviteProtection)),
		Section(fmt.Sprintf("%s**Raiding Protection**\n%s", iconPrefix("dw_dot"), stateLine(g.SecRaidProtection, fmt.Sprintf("%d/min trigger", g.RaidJoinThreshold))), GearBtn("sec_open_raid", g.SecRaidProtection)),
		Section(fmt.Sprintf("%s**Anti-Nuke**\n%s", iconPrefix("dw_shield"), stateLine(g.SecAntiNuke, fmt.Sprintf("%d trusted users", len(g.AntiNukeWhitelist)))), GearBtn("sec_open_antinuke", g.SecAntiNuke)),
		Section(fmt.Sprintf("%s**Hierarchy Shield**\n%s", iconPrefix("dw_crown"), stateLine(g.SecHierarchyShield, fmt.Sprintf("Ban %d • Kick %d/day", g.DailyBanLimit, g.DailyKickLimit))), GearBtn("sec_open_hierarchy", g.SecHierarchyShield)),
		Section(fmt.Sprintf("%s**Server Verification**\n%s", iconPrefix("dw_shield"), stateLine(g.SecVerification, "member verify gate")), GearBtn("sec_open_verify", g.SecVerification)),
		Row(
			Btn("Rate Limits • "+capFirst(g.RateLimitMode), "sec_open_ratelimit", BtnSuccess, "dw_clock"),
			Btn("Backup", "sec_open_backup", BtnSecondary, "dw_database"),
			DashboardBtn(dashURL),
		),
	}

	return []interface{}{Container(ColorGraphite, items...)}
}

func BuildSecurityModuleDetailV2(g *database.GuildConfig, mod, planTier string) []interface{} {
	statusText := func(on bool) string {
		if on {
			return fmt.Sprintf("%s**ARMED** — actively protecting this server", iconPrefix("dw_dot"))
		}
		return fmt.Sprintf("%s**OFF** — press **Arm** to protect the server", iconPrefix("dw_off"))
	}

	var items []interface{}
	items = append(items, Text(HeaderLine("SECURITY")))

	switch mod {
	case "badwords":
		aiStatus := fmt.Sprintf("%s**Off** — the word list alone protects the server", iconPrefix("dw_off"))
		aiBtnLabel := "AI Mode: Off"
		aiBtnStyle := BtnSecondary
		if g.SecBadWordsAI {
			aiStatus = fmt.Sprintf("%s**On** — starts working when Bad Words Protection is on", iconPrefix("dw_dot"))
			aiBtnLabel = "AI Mode: On"
			aiBtnStyle = BtnSuccess
		}
		if planTier == "basic" {
			aiBtnLabel = "AI Mode (Paid)"
		}
		wordsText := "No words added yet"
		if len(g.BadWordsList) > 0 {
			wordsText = "`" + strings.Join(g.BadWordsList, "`, `") + "`"
		}
		items = append(items,
			Text(fmt.Sprintf("## %sBad Words Protection\n%s\n\n**Current Bad Words**\n%s\n\n%s**Timeout**\n**%d minutes** at the %d violation\nChange it with **Penalty**\n\n**How it works**\n- Messages containing bad words are deleted immediately\n- The member gets a warning, or the timeout shown above\n\n%s**AI Mode**\n%s\nOn: the AI also catches abuse the word list misses (disguised spellings, context) — same penalty.",
				iconPrefix("dw_block"), statusText(g.SecBadWords), wordsText, iconPrefix("dw_clock"), g.BadWordsTimeoutMin, g.BadWordsViolationAt, iconPrefix("dw_ai"), aiStatus)),
			Sep(true),
			Row(
				Btn("Arm", "mod_arm_badwords", BtnSuccess, "dw_shield"),
				Btn("Off", "mod_off_badwords", BtnSecondary, "dw_off"),
				Btn("Block", "mod_add_badword", BtnSecondary, "dw_block"),
			),
			Row(
				Btn("Unblock All", "mod_clear_badwords", BtnSecondary, "dw_off"),
				Btn("List", "mod_list_badwords", BtnSecondary, "dw_logs"),
			),
			Row(
				Btn("Back", "sec_back_main", BtnSecondary, "dw_dot"),
				Btn("Penalty", "pen_open_badwords", BtnSecondary, "dw_clock"),
				Btn(aiBtnLabel, "mod_toggle_aimode", aiBtnStyle, "dw_ai"),
			),
		)

	case "bot":
		botsText := "No bots allowed yet"
		if len(g.AllowedBots) > 0 {
			botsText = "`" + strings.Join(g.AllowedBots, "`, `") + "`"
		}
		items = append(items,
			Text(fmt.Sprintf("## %sBot Protection\n%s\n\n**Allowed Bots**\n%s\n\n%s**Timeout**\n**%d minutes**, at once\nChange it with **Penalty**\n\n**How it works**\n- Only bots in the allowed list can join\n- Unauthorized bots are kicked immediately\n- The member who added the bot gets the timeout shown above",
				iconPrefix("dw_bot"), statusText(g.SecBotProtection), botsText, iconPrefix("dw_clock"), g.BotTimeoutMin)),
			Sep(true),
			Row(
				Btn("Arm", "mod_arm_bot", BtnSuccess, "dw_shield"),
				Btn("Off", "mod_off_bot", BtnSecondary, "dw_off"),
				Btn("Allow", "mod_add_bot", BtnSecondary, "dw_bot"),
			),
			Row(
				Btn("Revoke All", "mod_clear_bots", BtnSecondary, "dw_block"),
				Btn("Penalty", "pen_open_bot", BtnSecondary, "dw_clock"),
				Btn("Back", "sec_back_main", BtnSecondary, "dw_dot"),
			),
		)

	case "url":
		items = append(items,
			Text(fmt.Sprintf("## %sURL Protection\n%s\n\n**Allowed Channels**\n%d allowed channels (URLs blocked everywhere else)\n\n%s**Timeout**\n**%d minutes**, at once\nChange it with **Penalty**\n\n**How it works**\n- URLs are blocked in all channels except allowed ones\n- Messages with URLs are deleted immediately",
				iconPrefix("dw_link"), statusText(g.SecURLProtection), len(g.AllowedURLChannels), iconPrefix("dw_clock"), g.URLTimeoutMin)),
			Sep(true),
			Row(ChannelSelect("mod_select_url_ch", "Select channels to allow URLs...", []int{0, 5})),
			Row(
				Btn("Arm", "mod_arm_url", BtnSuccess, "dw_shield"),
				Btn("Off", "mod_off_url", BtnSecondary, "dw_off"),
				Btn("Revoke All", "mod_clear_url_ch", BtnSecondary, "dw_block"),
			),
			Row(
				Btn("Back", "sec_back_main", BtnSecondary, "dw_dot"),
				Btn("Penalty", "pen_open_url", BtnSecondary, "dw_clock"),
			),
		)

	case "attach":
		items = append(items,
			Text(fmt.Sprintf("## %sAttachment Protection\n%s\n\n**Allowed Channels**\n%d allowed channels (Attachments blocked everywhere else)\n\n%s**Timeout**\n**%d minutes**, at once\nChange it with **Penalty**\n\n**How it works**\n- Attachments are blocked in all channels except allowed ones\n- Messages with attachments are deleted immediately",
				iconPrefix("dw_logs"), statusText(g.SecAttachmentProtection), len(g.AllowedAttachChannels), iconPrefix("dw_clock"), g.AttachTimeoutMin)),
			Sep(true),
			Row(ChannelSelect("mod_select_attach_ch", "Select channels to allow attachments...", []int{0, 5})),
			Row(
				Btn("Arm", "mod_arm_attach", BtnSuccess, "dw_shield"),
				Btn("Off", "mod_off_attach", BtnSecondary, "dw_off"),
				Btn("Revoke All", "mod_clear_attach_ch", BtnSecondary, "dw_block"),
			),
			Row(
				Btn("Back", "sec_back_main", BtnSecondary, "dw_dot"),
				Btn("Penalty", "pen_open_attach", BtnSecondary, "dw_clock"),
			),
		)

	case "spam":
		items = append(items,
			Text(fmt.Sprintf("## %sSpam Protection\n%s\n\n%s**Timeout**\n**%d minutes**, at once\nChange it with **Penalty**\n\n**How it works**\n- Detects 3+ messages sent within 3 seconds\n- Detects rapid bursts and deletes spam immediately\n- The member gets timed out automatically",
				iconPrefix("dw_clock"), statusText(g.SecSpamProtection), iconPrefix("dw_clock"), g.SpamTimeoutMin)),
			Sep(true),
			Row(
				Btn("Arm", "mod_arm_spam", BtnSuccess, "dw_shield"),
				Btn("Off", "mod_off_spam", BtnSecondary, "dw_off"),
				Btn("Penalty", "pen_open_spam", BtnSecondary, "dw_clock"),
			),
			Row(Btn("Back", "sec_back_main", BtnSecondary, "dw_dot")),
		)

	case "webhook":
		items = append(items,
			Text(fmt.Sprintf("## %sWebhook Protection\n%s\n\n**Allowed Webhooks**\n%d webhooks allowed (all others deleted automatically)\n\n%s**Timeout**\n**%d minutes**, at once\nChange it with **Penalty**\n\n**How it works**\n- Automatically scans channels when a webhook is created/updated\n- Deletes unauthorized webhooks and punishes the creator",
				iconPrefix("dw_shield"), statusText(g.SecWebhookProtection), len(g.AllowedWebhooks), iconPrefix("dw_clock"), g.WebhookTimeoutMin)),
			Sep(true),
			Row(
				Btn("Arm", "mod_arm_webhook", BtnSuccess, "dw_shield"),
				Btn("Off", "mod_off_webhook", BtnSecondary, "dw_off"),
				Btn("Allow ID", "mod_add_webhook", BtnSecondary, "dw_shield"),
			),
			Row(
				Btn("Back", "sec_back_main", BtnSecondary, "dw_dot"),
				Btn("Penalty", "pen_open_webhook", BtnSecondary, "dw_clock"),
			),
		)

	case "invite":
		offInv := "Not set yet — set one with **Link**"
		if g.OfficialInvite != "" {
			offInv = g.OfficialInvite
		}
		editSt := fmt.Sprintf("%sOff", iconPrefix("dw_off"))
		if g.InviteEditProtection {
			editSt = fmt.Sprintf("%sOn", iconPrefix("dw_dot"))
		}
		items = append(items,
			Text(fmt.Sprintf("## %sInvite Protection\n%s\nEdit Invite Link Protection: %s\n\n%s**Official invite link**\n%s\n\n**Allowed to post invites (%d)**\nThe server owner and I are always allowed",
				iconPrefix("dw_block"), statusText(g.SecInviteProtection), editSt, iconPrefix("dw_link"), offInv, len(g.AllowedInviteUsers))),
			Sep(true),
			Row(UserSelect("mod_select_invite_users", "Search and tick members allowed to post invites...")),
			Row(
				Btn("Arm", "mod_arm_invite", BtnSuccess, "dw_shield"),
				Btn("Off", "mod_off_invite", BtnSecondary, "dw_off"),
				Btn("Edit Link Protection", "mod_toggle_edit_invite", BtnSecondary, "dw_settings"),
			),
			Row(
				Btn("Link", "mod_set_invite", BtnSecondary, "dw_link"),
				Btn("Back", "sec_back_main", BtnSecondary, "dw_dot"),
			),
		)

	case "raid":
		items = append(items,
			Text(fmt.Sprintf("## %sRaiding Protection\n%s\nStops waves of fake / self-bot accounts from joining and disrupting the server.\n\n**A new account is suspicious when**\n- **%d+ accounts join within 60 seconds** (a raid)\n- The account is **younger than %d hour(s)**\n\n**What happens to it**\n- Server-muted immediately and gets a DM: *\"Are you human?\"* with a **Verify** button",
				iconPrefix("dw_dot"), statusText(g.SecRaidProtection), g.RaidJoinThreshold, g.RaidAccountAgeHr)),
			Sep(true),
			Row(
				Btn("Arm", "mod_arm_raid", BtnSuccess, "dw_shield"),
				Btn("Off", "mod_off_raid", BtnSecondary, "dw_off"),
				Btn("Tune", "mod_open_raid_tune", BtnSecondary, "dw_settings"),
			),
			Row(Btn("Back", "sec_back_main", BtnSecondary, "dw_dot")),
		)

	case "raid_tune":
		items = append(items,
			Text(fmt.Sprintf("## %sRaiding Protection — Settings\nPick a value in each dropdown; it is saved at once.\n\n**Raid Threshold:** `%d accounts` within a minute\n**Account Age:** `%d hour(s)`",
				iconPrefix("dw_settings"), g.RaidJoinThreshold, g.RaidAccountAgeHr)),
			Sep(true),
			Row(StringSelect("tune_raid_count", "Raid join threshold...", []map[string]interface{}{
				SelectOpt("5 accounts join within a minute", "High sensitivity", "5", "dw_dot", g.RaidJoinThreshold == 5),
				SelectOpt("10 accounts join within a minute", "Recommended", "10", "dw_dot", g.RaidJoinThreshold == 10),
				SelectOpt("20 accounts join within a minute", "Large servers", "20", "dw_dot", g.RaidJoinThreshold == 20),
			})),
			Row(StringSelect("tune_raid_age", "Minimum account age...", []map[string]interface{}{
				SelectOpt("Account age: 1 hour", "Recommended", "1", "dw_clock", g.RaidAccountAgeHr == 1),
				SelectOpt("Account age: 24 hours", "Strict new-account filter", "24", "dw_clock", g.RaidAccountAgeHr == 24),
				SelectOpt("Account age: 7 days", "Ultra strict", "168", "dw_clock", g.RaidAccountAgeHr == 168),
			})),
			Row(Btn("Back", "sec_open_raid", BtnSecondary, "dw_dot")),
		)

	case "antinuke":
		items = append(items,
			Text(fmt.Sprintf("## %sAnti-Nuke • Sentinel\n%s\n\n**Response**\nEvery nuke violation -> **%s** and the damage is undone\n\n**Modules • 46 of 46 on**\nChannels • categories • roles • members • bots • apps • integrations • webhooks • emojis • stickers • server • events • invites • purges • AutoMod • soundboard • onboarding\n\n**Allowlist • %d** trusted users",
				iconPrefix("dw_shield"), statusText(g.SecAntiNuke), strings.ToUpper(g.AntiNukePunishment), len(g.AntiNukeWhitelist))),
			Sep(true),
			Row(UserSelect("mod_select_antinuke_users", "Search and tick trusted users or bots...")),
			Row(
				Btn("Arm", "mod_arm_antinuke", BtnSuccess, "dw_shield"),
				Btn("Off", "mod_off_antinuke", BtnSecondary, "dw_off"),
				Btn("Modules (46)", "mod_open_antinuke_modules", BtnSecondary, "dw_settings"),
			),
			Row(Btn("Back", "sec_back_main", BtnSecondary, "dw_dot")),
		)

	case "antinuke_modules":
		items = append(items,
			Text(fmt.Sprintf("## %sAnti-Nuke — 46 Sentinel Protections\nEvery protection is **ON** while Anti-Nuke is armed:\n\n- `Anti-Channel Create / Delete / Update` • `Anti-Mass Channel`\n- `Anti-Role Create / Delete / Update` • `Anti-Mass Role`\n- `Member Update Protection` • `Dangerous Permissions Guard`\n- `Anti-Bot Add` • `Anti-Bot Spam` • `Anti-Integration`\n- `Anti-Webhook Create / Delete / Update` • `Anti-Mass Webhook`\n- `Anti-Emoji & Sticker Create / Delete / Update`\n- `Anti-Guild Update` • `Anti-Kick` • `Anti-Ban` • `Anti-Mass Ban`\n- `Mass Ban Recovery` • `Anti-Unban` • `Anti-Member Prune` • `Anti-Bulk Delete`\n- `Anti-Event Create / Delete / Update` • `Anti-Dangerous Invite`\n- `Anti-External App Spam` • `Anti-@everyone Dangerous Permission`\n- `Anti-Mass Kick` • `Anti-Mass Disconnect / Move` • `Anti-AutoMod / Soundboard / Onboarding`",
				iconPrefix("dw_shield"))),
			Sep(true),
			Row(Btn("Back", "sec_open_antinuke", BtnSecondary, "dw_dot")),
		)

	case "hierarchy":
		pauseLabel := "Pause Commands"
		if g.HierarchyPaused {
			pauseLabel = "Resume Commands"
		}
		items = append(items,
			Text(fmt.Sprintf("## %sHierarchy Shield\n%s\nModeration goes through DARKWALL commands with daily caps per moderator.\n\n**Daily limits per moderator**\nBan **%d** • Kick **%d** • Timeout **%d**\nOver a limit -> Server Owner gets an instant DM alert\n\n**Commands**\n`/ban` `/unban` `/kick` `/timeout` `/untimeout` `/warn` `/clearwarning`",
				iconPrefix("dw_crown"), statusText(g.SecHierarchyShield), g.DailyBanLimit, g.DailyKickLimit, g.DailyTimeoutLimit)),
			Sep(true),
			Row(StringSelect("hierarchy_limit_select", "Change a daily limit...", []map[string]interface{}{
				SelectOpt("Bans per moderator", fmt.Sprintf("Currently %d/day", g.DailyBanLimit), "ban", "dw_block", false),
				SelectOpt("Kicks per moderator", fmt.Sprintf("Currently %d/day", g.DailyKickLimit), "kick", "dw_bot", false),
				SelectOpt("Timeouts per moderator", fmt.Sprintf("Currently %d/day", g.DailyTimeoutLimit), "timeout", "dw_clock", false),
			})),
			Row(
				Btn("Arm", "mod_arm_hierarchy", BtnSuccess, "dw_shield"),
				Btn("Off", "mod_off_hierarchy", BtnSecondary, "dw_off"),
				Btn(pauseLabel, "mod_toggle_hierarchy_pause", BtnSecondary, "dw_clock"),
			),
			Row(Btn("Back", "sec_back_main", BtnSecondary, "dw_dot")),
		)

	case "verify":
		staffLabel := "Auto-verify staff: Off"
		staffStyle := BtnSecondary
		if g.AutoVerifyStaff {
			staffLabel = "Auto-verify staff: On"
			staffStyle = BtnSuccess
		}
		items = append(items,
			Text(fmt.Sprintf("## %sServer Verification\n%s\nUnverified members click **Verify** in your verify channel to receive the Verified role automatically.\n\n**Verified Role:** %s",
				iconPrefix("dw_shield"), statusText(g.SecVerification), roleTag(g.VerifiedRole))),
			Sep(true),
			Row(RoleSelect("mod_select_verify_role", "Select Verified Role...")),
			Row(
				Btn("Arm", "mod_arm_verify", BtnSuccess, "dw_shield"),
				Btn("Off", "mod_off_verify", BtnSecondary, "dw_off"),
				Btn("Post Verify Panel Here", "mod_post_verify_panel", BtnSecondary, "dw_shield"),
			),
			Row(
				Btn("Back", "sec_back_main", BtnSecondary, "dw_dot"),
				Btn(staffLabel, "mod_toggle_autostaff", staffStyle, "dw_crown"),
			),
		)

	case "ratelimit":
		items = append(items,
			Text(fmt.Sprintf("## %sRate Limits\n%s**ALWAYS ON** — every command, button, menu and form has its own limit.\n\n**Strictness:** `%s`\n- `!help`: 3 per 1 min\n- `Info commands`: 5 per 30s\n- `!clear`: 3 per 30s\n- `Voice (whole server)`: 2 per 30s\n- `!serverlock` / `!unlock`: 1 per 1 min\n- `/ban` `/kick` `/timeout`: 6 per 30s\n- `Panels`: 4 per 30s",
				iconPrefix("dw_clock"), iconPrefix("dw_dot"), capFirst(g.RateLimitMode))),
			Sep(true),
			Row(StringSelect("rl_strictness_select", "Strictness...", []map[string]interface{}{
				SelectOpt("Relaxed — double allowance", "More room for busy servers", "relaxed", "dw_dot", g.RateLimitMode == "relaxed"),
				SelectOpt("Normal (recommended)", "Balanced protection", "normal", "dw_dot", g.RateLimitMode == "normal"),
				SelectOpt("Strict — half allowance", "Tight anti-spam limits", "strict", "dw_block", g.RateLimitMode == "strict"),
			})),
			Row(Btn("Back", "sec_back_main", BtnSecondary, "dw_dot")),
		)

	case "backup":
		items = append(items,
			Text(fmt.Sprintf("## %sBackup & Restore\nSave the server's structure (roles, categories, channels, permissions). Keep DARKWALL's role at the top of the role list for full protection.",
				iconPrefix("dw_database"))),
			Sep(true),
			Row(
				Btn("Save Backup (Slot 1)", "sec_backup_1", BtnSuccess, "dw_database"),
				Btn("Back", "sec_back_main", BtnSecondary, "dw_dot"),
			),
		)
	}

	return []interface{}{Container(ColorGraphite, items...)}
}

func BuildPenaltyPageV2(g *database.GuildConfig, mod string) []interface{} {
	curMin := 5
	switch mod {
	case "badwords":
		curMin = g.BadWordsTimeoutMin
	case "bot":
		curMin = g.BotTimeoutMin
	case "url":
		curMin = g.URLTimeoutMin
	case "attach":
		curMin = g.AttachTimeoutMin
	case "spam":
		curMin = g.SpamTimeoutMin
	case "webhook":
		curMin = g.WebhookTimeoutMin
	}

	items := []interface{}{
		Text(HeaderLine("SECURITY")),
		Text(fmt.Sprintf("## %s%s Protection — Timeout\nMembers who violate this protection are timed out automatically.\n\n**Current Timeout:** `%d minutes`",
			iconPrefix("dw_clock"), capFirst(mod), curMin)),
		Sep(true),
		Row(StringSelect("pen_set_"+mod, "Timeout duration...", []map[string]interface{}{
			SelectOpt("2 minutes", "", "2", "dw_clock", curMin == 2),
			SelectOpt("5 minutes", "", "5", "dw_clock", curMin == 5),
			SelectOpt("10 minutes", "", "10", "dw_clock", curMin == 10),
			SelectOpt("30 minutes", "", "30", "dw_clock", curMin == 30),
			SelectOpt("1 hour", "", "60", "dw_clock", curMin == 60),
			SelectOpt("1 day", "", "1440", "dw_clock", curMin == 1440),
		})),
		Row(Btn("Back", "sec_open_"+mod, BtnSecondary, "dw_dot")),
	}
	return []interface{}{Container(ColorGraphite, items...)}
}

func BuildSetupV2(g *database.GuildConfig, dashURL string) []interface{} {
	chLabel := func(id, fallback string) string {
		if id == "" {
			return fallback
		}
		return fmt.Sprintf("Sends to <#%s>", id)
	}
	roleLabel := func(id, fallback string) string {
		if id == "" {
			return fallback
		}
		return fmt.Sprintf("Assigned: <@&%s>", id)
	}

	headerBlock := fmt.Sprintf("%s\n## %sServer Setup\nEverything the bot can do for this server.\nPress %sbeside a feature to set it up or change it (green = set up).",
		HeaderLine("SECURITY"), iconPrefix("dw_settings"), iconPrefix("dw_settings"))

	items := []interface{}{
		Text(headerBlock),
		Sep(true),
		Section(fmt.Sprintf("%s**Welcome**\n%s", iconPrefix("dw_dot"), chLabel(g.WelcomeChannel, "Greet new members in a channel and by DM")), GearBtn("setup_open_welcome", g.WelcomeChannel != "")),
		Section(fmt.Sprintf("%s**Goodbye**\n%s", iconPrefix("dw_off"), chLabel(g.GoodbyeChannel, "Say farewell when a member leaves")), GearBtn("setup_open_goodbye", g.GoodbyeChannel != "")),
		Section(fmt.Sprintf("%s**Invite Tracking**\n%s", iconPrefix("dw_link"), chLabel(g.InviteTrackingChannel, "Show who invited each new member")), GearBtn("setup_open_invites", g.InviteTrackingChannel != "")),
		Section(fmt.Sprintf("%s**Drag Me**\n%s", iconPrefix("dw_bot"), func() string {
			if g.DragMeEnabled {
				return "Enabled • Let members move themselves between voice channels"
			}
			return "Let members move themselves between voice channels"
		}()), GearBtn("setup_toggle_dragme", g.DragMeEnabled)),
		Section(fmt.Sprintf("%s**AFK Detection**\n%s", iconPrefix("dw_clock"), chLabel(g.AFKChannel, "Move self-deafened people to an AFK channel (never bots)")), GearBtn("setup_open_afk", g.AFKChannel != "")),
		Section(fmt.Sprintf("%s**Temp Voice Channels**\n%s", iconPrefix("dw_bot"), chLabel(g.TempVCTrigger, "Join-to-create personal voice channels")), GearBtn("setup_open_tempvc", g.TempVCTrigger != "")),
		Section(fmt.Sprintf("%s**Mention DM**\n%s", iconPrefix("dw_ai"), func() string {
			if g.MentionDM {
				return "Enabled • DM members when they are mentioned"
			}
			return "Disabled • DM members when they are mentioned"
		}()), GearBtn("setup_toggle_mentiondm", g.MentionDM)),
		Section(fmt.Sprintf("%s**Logs**\n%s", iconPrefix("dw_logs"), chLabel(g.ServerLogChannel, "Ban, role, voice and deleted-message logs")), GearBtn("setup_open_logs", g.ServerLogChannel != "")),
		Section(fmt.Sprintf("%s**Nickname Prefix / Suffix**\n%s", iconPrefix("dw_crown"), func() string {
			if g.NickPrefix != "" || g.NickSuffix != "" {
				return fmt.Sprintf("Active • `%s` / `%s`", g.NickPrefix, g.NickSuffix)
			}
			return "Add a prefix or suffix to every member's nickname"
		}()), GearBtn("setup_open_nick", g.NickPrefix != "" || g.NickSuffix != "")),
		Section(fmt.Sprintf("%s**Common Role**\n%s", iconPrefix("dw_shield"), roleLabel(g.CommonRole, "One empty role every member gets (zero permissions)")), GearBtn("setup_open_commonrole", g.CommonRole != "")),
		Section(fmt.Sprintf("%s**Tickets**\n%s", iconPrefix("dw_database"), chLabel(g.TicketCategory, "Private support tickets with staff roles, logs and transcripts")), GearBtn("setup_open_tickets", g.TicketCategory != "")),
		Row(
			Btn("Admin Role Approval", "setup_open_adminrole", BtnSecondary, "dw_crown"),
			Btn("Bot Profile", "setup_open_profile", BtnSecondary, "dw_bot"),
			DashboardBtn(dashURL),
		),
	}

	return []interface{}{Container(ColorGraphite, items...)}
}

func BuildSetupSubPageV2(g *database.GuildConfig, sub string) []interface{} {
	var items []interface{}
	items = append(items, Text(HeaderLine("SECURITY")))

	switch sub {
	case "welcome":
		items = append(items,
			Text(fmt.Sprintf("## %sWelcome — choose a channel\nPick the text channel where welcome messages will be sent.\n\n**Channel:** %s\n**Message:** `%s`",
				iconPrefix("dw_dot"), chTag(g.WelcomeChannel), g.WelcomeMessage)),
			Sep(true),
			Row(ChannelSelect("set_ch_welcome", "Select a channel", []int{0, 5})),
			Row(
				Btn("Edit Message & Banner", "setup_modal_welcome", BtnSecondary, "dw_settings"),
				Btn("Disable", "setup_off_welcome", BtnDanger, "dw_off"),
				Btn("Back", "setup_back_main", BtnSecondary, "dw_dot"),
			),
		)
	case "goodbye":
		items = append(items,
			Text(fmt.Sprintf("## %sGoodbye — choose a channel\nPick the text channel where goodbye messages will be sent.\n\n**Channel:** %s",
				iconPrefix("dw_off"), chTag(g.GoodbyeChannel))),
			Sep(true),
			Row(ChannelSelect("set_ch_goodbye", "Select a channel", []int{0, 5})),
			Row(
				Btn("Disable", "setup_off_goodbye", BtnDanger, "dw_off"),
				Btn("Back", "setup_back_main", BtnSecondary, "dw_dot"),
			),
		)
	case "invites":
		items = append(items,
			Text(fmt.Sprintf("## %sInvite Tracking — choose a channel\nPick the channel to log new member joins.\n\n**Channel:** %s",
				iconPrefix("dw_link"), chTag(g.InviteTrackingChannel))),
			Sep(true),
			Row(ChannelSelect("set_ch_invites", "Select a channel", []int{0, 5})),
			Row(
				Btn("Disable", "setup_off_invites", BtnDanger, "dw_off"),
				Btn("Back", "setup_back_main", BtnSecondary, "dw_dot"),
			),
		)
	case "afk":
		items = append(items,
			Text(fmt.Sprintf("## %sAFK — choose the AFK voice channel\nPick the voice channel that self-deafened members are moved to.\n\n**Channel:** %s",
				iconPrefix("dw_clock"), chTag(g.AFKChannel))),
			Sep(true),
			Row(ChannelSelect("set_ch_afk", "Select a channel", []int{2})),
			Row(
				Btn("Disable", "setup_off_afk", BtnDanger, "dw_off"),
				Btn("Back", "setup_back_main", BtnSecondary, "dw_dot"),
			),
		)
	case "tempvc":
		items = append(items,
			Text(fmt.Sprintf("## %sSelect Temp VC Channels\nPick the voice channel that acts as **Join to Create**.\n\n**Trigger VC:** %s",
				iconPrefix("dw_bot"), chTag(g.TempVCTrigger))),
			Sep(true),
			Row(ChannelSelect("set_ch_tempvc", "Select voice channel", []int{2})),
			Row(
				Btn("Done", "setup_back_main", BtnSuccess, "dw_shield"),
				Btn("Disable", "setup_off_tempvc", BtnDanger, "dw_off"),
			),
		)
	case "logs":
		items = append(items,
			Text(fmt.Sprintf("## %sLogs Configuration\nChoose the channel for server & security logs:\n\n- **Ban Log** • %s\n- **Role Log** • %s\n- **VC Log** • %s\n- **Message Log** • %s\n- **Server Logs** • %s",
				iconPrefix("dw_logs"), chTag(g.BanLogChannel), chTag(g.RoleLogChannel), chTag(g.VCLogChannel), chTag(g.MsgLogChannel), chTag(g.ServerLogChannel))),
			Sep(true),
			Row(ChannelSelect("set_ch_all_logs", "Select a channel for all logs...", []int{0, 5})),
			Row(
				Btn("Disable Logs", "setup_off_logs", BtnDanger, "dw_off"),
				Btn("Back", "setup_back_main", BtnSecondary, "dw_dot"),
			),
		)
	case "nick":
		items = append(items,
			Text(fmt.Sprintf("## %sNickname Configuration\n**Set Prefix / Suffix:** Add text before and/or after every new member's name\n\n- **Prefix:** `%s`\n- **Suffix:** `%s`",
				iconPrefix("dw_crown"), orNotSet(g.NickPrefix), orNotSet(g.NickSuffix))),
			Sep(true),
			Row(
				Btn("Tag", "setup_modal_nick", BtnSecondary, "dw_crown"),
				Btn("Clear", "setup_clear_nick", BtnDanger, "dw_off"),
				Btn("Back", "setup_back_main", BtnSecondary, "dw_dot"),
			),
		)
	case "commonrole":
		items = append(items,
			Text(fmt.Sprintf("## %sCommon Role\nOne empty role (zero permissions) that every member gets when they join.\n\n**Current:** %s",
				iconPrefix("dw_shield"), roleTag(g.CommonRole))),
			Sep(true),
			Row(RoleSelect("set_role_common", "Select Common Role...")),
			Row(
				Btn("Disable", "setup_off_commonrole", BtnDanger, "dw_off"),
				Btn("Back", "setup_back_main", BtnSecondary, "dw_dot"),
			),
		)
	case "tickets":
		items = append(items,
			Text(fmt.Sprintf("## %sTickets • Setup\nPrivate support channels with automatic Staff Role access & Close button.\n\n- **Category** • %s\n- **Staff** • %s\n- **One per member** • %s",
				iconPrefix("dw_database"), chTag(g.TicketCategory), roleTag(g.TicketStaffRole), func() string {
					if g.TicketOnePerUser {
						return "On"
					}
					return "Off"
				}())),
			Sep(true),
			Row(ChannelSelect("set_ch_ticket_cat", "Ticket Category", []int{4})),
			Row(RoleSelect("set_role_ticket_staff", "Staff Roles")),
			Row(
				Btn("One Per Member: Toggle", "setup_toggle_ticket_one", BtnSuccess, "dw_shield"),
				Btn("Post Panel", "setup_post_ticket_panel", BtnSecondary, "dw_database"),
				Btn("Back", "setup_back_main", BtnSecondary, "dw_dot"),
			),
		)
	case "adminrole":
		items = append(items,
			Text(fmt.Sprintf("## %sAdmin Role Approval\nSelect an Admin Role allowed to access DARKWALL settings with the server password.\n\n**Approved Role:** %s",
				iconPrefix("dw_crown"), roleTag(g.AdminApprovalRole))),
			Sep(true),
			Row(RoleSelect("set_role_admin", "Select Admin Role...")),
			Row(Btn("Back", "setup_back_main", BtnSecondary, "dw_dot")),
		)
	case "profile":
		items = append(items,
			Text(fmt.Sprintf("## %sBot Profile\nCustomize DARKWALL's profile picture and banner:\n- `!setavatar <image_url>`\n- `!setbanner <image_url>`",
				iconPrefix("dw_bot"))),
			Sep(true),
			Row(Btn("Back", "setup_back_main", BtnSecondary, "dw_dot")),
		)
	}

	return []interface{}{Container(ColorGraphite, items...)}
}

func BuildHelpV2(page, viewerID, ownerID, supportInvite, dashURL string) []interface{} {
	isBotOwner := viewerID == ownerID

	var body string
	switch page {
	case "slash":
		body = fmt.Sprintf("## %sSlash Commands\nType `/` to use them. %s= needs the server password.\n\n**Server Owner & Setup**\n`/setup` %s— every server feature\n`/security` %s— protections and Anti-Nuke\n`/reset` — reset server password (owner)\n`/createpassword` — create or change\n`/plans` — view BOT ONLY & BOT + AI pricing\n`/redeem` — activate server license key\n`/setapikey` — set Groq/Gemini API key\n\n**Members & Moderation**\n`/channel_status` • `/security_status` • `/dashboard`\n`/ban` `/unban` `/kick` `/timeout` `/untimeout` `/warn` `/clearwarning`",
			iconPrefix("dw_shield"), iconPrefix("dw_settings"), iconPrefix("dw_settings"), iconPrefix("dw_settings"))
	case "prefix1":
		body = fmt.Sprintf("## %sPrefix Commands • Voice\n`vc` = only your voice channel • `all` = every voice channel. Your command deletes after 10 s, bot reply after 50 s.\n\n**Mute & deafen**\n`!muteall` `!ma` — mute everyone\n`!unmuteall` `!uma` — unmute everyone\n`!deafenall` `!da` — deafen everyone\n`!undeafenall` `!uda` — undeafen everyone\n`!mutevc` `!mvc` — mute your channel\n`!unmutevc` `!umv` — unmute your channel\n`!deafenvc` `!dvc` — deafen your channel\n`!undeafenvc` `!udv` — undeafen your channel\n\n**Move & disconnect**\n`!moveall` `!mva` • `!movevc` `!mvv`\n`!disconnectall` `!dca` • `!disconnectvc` `!dvv`\n`!vcinfo` `!vci` • `@DARKWALL` — join/leave VC",
			iconPrefix("dw_bot"))
	case "prefix2":
		ownerBlock := ""
		if isBotOwner {
			ownerBlock = "\n\n**Bot Owner (`Error` — Server & Direct DM)**\n`!genkey <days> <basic|ai>` • `!grantfriend <guild_id>`\n`!grantowner <guild_id>` • `!revokekey <key|guild_id>`\n`!setcfg <guild_id> <key> <val>` • `!status`\n`!servers` • `!leaveserver` • `!purgeguilds` • `!guildinfo`\n`!setprefix` • `!setplan` • `!setname` • `!setavatar` • `!setbanner` • `!broadcast` • `!cleardm`"
		}
		body = fmt.Sprintf("## %sPrefix Commands • Server\nModeration and server info commands.\n\n**Moderation**\n`!clear` `!cl` — delete messages (`!clear 20`)\n`!serverlock` `!sl` — lock every channel\n`!unlock` `!ul` — lift the lockdown\n\n**Info**\n`!serverinfo` `!si` • `!userinfo` `!ui` • `!avatar` `!av` • `!admins` `!adm` • `!ping` `!p` • `!help` `!h`%s",
			iconPrefix("dw_settings"), ownerBlock)
	case "features":
		body = fmt.Sprintf("## %sFeatures\nEverything here is set up in `/setup`.\n\n**Members**\n**Welcome / Goodbye** — channel message + DM\n**Invite tracking** — log new member joins\n**Nickname tag** — prefix / suffix on every nickname\n**Mention DMs** — a DM when you are mentioned\n**Tickets** — private support channels, staff roles & Close button\n\n**Voice**\n**Temp voice channels** — join-to-create, auto-deleted\n**Drag Me** — move yourself between channels\n**AFK** — deafened people moved to the AFK channel\n\n**Logs & Dashboard**\n**Logs** — bans, roles, voice, deleted messages, Server Logs",
			iconPrefix("dw_crown"))
	case "aegis":
		body = fmt.Sprintf("## %sObsidian Aegis\nDARKWALL's security core — layered, sealed and always watching.\n\n**Sealed settings**\nEvery change needs the server password.\n5 wrong tries -> 10-minute lockout and the owner is alerted • bcrypt-hashed\n\n**Sentinel Anti-Nuke**\n46 modules read the audit log the moment it changes: the attacker is kicked/banned and the damage undone.",
			iconPrefix("dw_shield"))
	case "security":
		body = fmt.Sprintf("## %sSecurity\nEverything here is in `/security` (password sealed).\n\n**Protections**\n%s**Bad words** — blocked words & AI filter deleted\n%s**Bots** — unapproved bots removed\n%s**Links • Files** — only in allowed channels\n%s**Spam** — floods and repeats deleted\n%s**Webhooks** — unapproved webhooks deleted\n%s**Invites** — only the official link\n%s**Raids** — new accounts muted until they verify\n\n**Anti-Nuke • Sentinel**\n46 modules, instant BAN/KICK + undo",
			iconPrefix("dw_ai"), iconPrefix("dw_block"), iconPrefix("dw_bot"), iconPrefix("dw_link"), iconPrefix("dw_clock"), iconPrefix("dw_shield"), iconPrefix("dw_block"), iconPrefix("dw_dot"))
	case "password":
		body = fmt.Sprintf("## %sPassword\nOne server password guards every settings change.\n\n**Asked from everyone, every time**\n`/setup` • `/security` • `/reset`\n\n**Manage**\n`/createpassword` — create, or change\n`/reset` — owner resets password\n\n**Guarding**\n5 wrong tries in 10 min -> locked out 10 min, owner told • stored with bcrypt",
			iconPrefix("dw_crown"))
	default:
		page = "home"
		body = fmt.Sprintf("## %sDARKWALL • Help Center\nPick a page from the menu below.\n\n**Pages**\n%s**Slash commands** — setup, security, reset, moderation\n%s**Prefix commands** — voice moderation, lockdown, info\n%s**Features** — welcome, logs, voice, tickets\n%s**Obsidian Aegis** — the security core\n%s**Security** — protections, Anti-Nuke, timeouts\n%s**Password** — who must enter it and when\n\n**Start here**\n`/redeem` -> `/createpassword` -> `/security` -> arm Anti-Nuke -> `/setup`",
			iconPrefix("dw_dot"), iconPrefix("dw_shield"), iconPrefix("dw_bot"), iconPrefix("dw_crown"), iconPrefix("dw_database"), iconPrefix("dw_ai"), iconPrefix("dw_settings"))
	}

	sel := StringSelect("help_menu_select", "Select a help page to view...", []map[string]interface{}{
		SelectOpt("Home", "Back to the main help page", "home", "dw_dot", page == "home"),
		SelectOpt("Slash Commands", "Configuration & moderation commands", "slash", "dw_shield", page == "slash"),
		SelectOpt("Prefix Commands (1/2)", "Voice moderation commands (!muteall, etc.)", "prefix1", "dw_bot", page == "prefix1"),
		SelectOpt("Prefix Commands (2/2)", "!clear, !serverlock, !serverinfo & more", "prefix2", "dw_settings", page == "prefix2"),
		SelectOpt("Features", "Detailed feature explanations", "features", "dw_crown", page == "features"),
		SelectOpt("Obsidian Aegis", "The security core", "aegis", "dw_database", page == "aegis"),
		SelectOpt("Security", "Security & protection features", "security", "dw_ai", page == "security"),
		SelectOpt("Password System", "Admin authentication info", "password", "dw_settings", page == "password"),
	})

	btnRow := []interface{}{
		Btn("", "help_close_btn", BtnDanger, "dw_block"),
		LinkBtn("Contact Developer (Error)", fmt.Sprintf("https://discord.com/users/%s", ownerID), "dw_crown"),
		DashboardBtn(dashURL),
	}
	if strings.TrimSpace(supportInvite) != "" {
		btnRow = append(btnRow, LinkBtn("Support Server", supportInvite, "dw_shield"))
	}

	items := []interface{}{
		Text(HeaderLine("SECURITY")),
		Text(body),
		Text(fmt.Sprintf("-# %s • Developer: Error", capFirst(page))),
		Row(sel),
		Row(btnRow...),
	}
	return []interface{}{Container(ColorGraphite, items...)}
}

func BuildCustomerDMV2(basicPrice, aiPrice, upi, paypal, ownerID, dashURL string) []interface{} {
	body := fmt.Sprintf("## %sDARKWALL • Commercial & Support Portal\nZero-Trust Discord Security • Sentinel Anti-Nuke (46 Modules) • AI Abuse Filter\n\n%s**PLAN 1: BOT ONLY — `%s`**\n- Sentinel Anti-Nuke (46 Modules) + Auto-Recovery\n- Anti-Raid, Bot, Webhook, Invite & Spam Shields\n- Hierarchy Shield, Bcrypt Password Gate & Backup Vault\n\n%s**PLAN 2: BOT + AI — `%s`**\n- Everything in **BOT ONLY**\n- **AI Abuse & Obfuscation Filter** Unlocked (Dedicated API Key included)\n\n%s**Payment Details**\n- **UPI (India):** `%s`\n- **PayPal (Global):** `%s`\n\n*To purchase a license key or request a Friend Pass, DM Developer **Error** directly using the button below.*",
		iconPrefix("dw_shield"), iconPrefix("dw_shield"), basicPrice, iconPrefix("dw_ai"), aiPrice, iconPrefix("dw_database"), upi, paypal)

	return []interface{}{
		Container(ColorGraphite,
			Text(HeaderLine("COMMERCIAL")),
			Text(body),
			Sep(true),
			Row(
				LinkBtn("Contact Developer (Error)", fmt.Sprintf("https://discord.com/users/%s", ownerID), "dw_crown"),
				DashboardBtn(dashURL),
			),
		),
	}
}

func BuildDashboardComingSoonV2(ownerID string) []interface{} {
	body := fmt.Sprintf("## %sDARKWALL • Web Dashboard\n**Status:** `COMING SOON`\n\nThe official **DARKWALL Web Control Dashboard** is currently under active development by **Error**.\n\n**What's Coming:**\n- Live Web Control Panel for `/security` & `/setup`\n- Real-Time Sentinel Anti-Nuke & Audit Logs\n- One-Click License & Backup Vault Management\n\n*Meanwhile, all 46 Anti-Nuke modules & 11 protections are 100% live inside Discord via `/security` and `/setup`.*",
		iconPrefix("dw_crown"))

	return []interface{}{
		Container(ColorGraphite,
			Text(HeaderLine("WEB DASHBOARD")),
			Text(body),
			Sep(true),
			Row(LinkBtn("Contact Developer (Error)", fmt.Sprintf("https://discord.com/users/%s", ownerID), "dw_crown")),
		),
	}
}

func BuildLockedV2(guildName, ownerID, supportInvite, dashURL string) []interface{} {
	body := fmt.Sprintf("## %sDARKWALL • Server Locked\n**%s** does not have an active **DARKWALL** license.\n\n**How to Activate**\n- View plans with `/plans` (`BOT ONLY` or `BOT + AI`)\n- Click **Contact Developer (Error)** below to get your key\n- Run `/redeem <LICENSE_KEY>` to unlock all 11 shields",
		iconPrefix("dw_block"), guildName)

	btns := []interface{}{
		LinkBtn("Contact Developer (Error)", fmt.Sprintf("https://discord.com/users/%s", ownerID), "dw_crown"),
		DashboardBtn(dashURL),
	}
	if strings.TrimSpace(supportInvite) != "" {
		btns = append(btns, LinkBtn("Support Server", supportInvite, "dw_shield"))
	}

	return []interface{}{
		Container(ColorGraphite,
			Text(HeaderLine("SECURITY")),
			Text(body),
			Sep(true),
			Row(btns...),
		),
	}
}

func BuildPlansV2(basicPrice, aiPrice, upi, paypal, ownerID, dashURL string) []interface{} {
	body := fmt.Sprintf("## %sDARKWALL • Commercial Plans\n\n%s**PLAN 1: BOT ONLY — `%s`**\n- Sentinel Anti-Nuke (46 Modules) + Auto-Recovery\n- Anti-Raid, Bot, Webhook, Invite & Spam Shields\n- Hierarchy Shield, Bcrypt Password Gate & Backup Vault\n\n%s**PLAN 2: BOT + AI — `%s`**\n- Everything in **BOT ONLY**\n- **AI Abuse & Obfuscation Filter** Unlocked (Dedicated API Key included)\n\n%s**Payment Methods**\n- **UPI (India):** `%s`\n- **PayPal (Global):** `%s`\n\n*Send payment screenshot in DM to Developer **Error** to receive your key instantly.*",
		iconPrefix("dw_crown"), iconPrefix("dw_shield"), basicPrice, iconPrefix("dw_ai"), aiPrice, iconPrefix("dw_database"), upi, paypal)

	return []interface{}{
		Container(ColorGraphite,
			Text(HeaderLine("COMMERCIAL")),
			Text(body),
			Sep(true),
			Row(
				LinkBtn("Contact Developer (Error)", fmt.Sprintf("https://discord.com/users/%s", ownerID), "dw_crown"),
				DashboardBtn(dashURL),
			),
		),
	}
}

func BuildStatusCardV2(title, body string, color int) []interface{} {
	if color == 0 {
		color = ColorGraphite
	}
	return []interface{}{
		Container(color,
			Text(HeaderLine("SECURITY")),
			Text(fmt.Sprintf("## %s\n%s", title, body)),
		),
	}
}

func chTag(id string) string {
	if id == "" {
		return "Not set"
	}
	return fmt.Sprintf("<#%s>", id)
}

func roleTag(id string) string {
	if id == "" {
		return "Not set"
	}
	return fmt.Sprintf("<@&%s>", id)
}

func orNotSet(v string) string {
	if v == "" {
		return "Not set"
	}
	return v
}

func BuildChannelStatusBoardV2(guildName string, totalMembers, onlineMembers, voiceUsers, textChannels, voiceChannels, roleCount, armedShields int, planTier, rateMode string, pingMs int64, updatedUnix int64) []interface{} {
	body := fmt.Sprintf("## %s%s • Live Server & Security Status\nReal-time telemetry board • auto-refreshing live\n\n"+
		"%s**Server Telemetry**\n"+
		"- **Total Members:** `%d`  •  **Online:** `%d`\n"+
		"- **Active Voice Users:** `%d`\n"+
		"- **Channels:** `%d Text` / `%d Voice`  •  **Roles:** `%d`\n\n"+
		"%s**DARKWALL Security Engine**\n"+
		"- **License Plan:** `%s`  •  **Rate Limits:** `%s`\n"+
		"- **Armed Shields:** `%d / 11`  •  **Sentinel Anti-Nuke:** `46 Modules`\n"+
		"- **Gateway Latency:** `%dms`\n\n"+
		"-# Last Updated: <t:%d:R> • Developer: Error",
		iconPrefix("dw_shield"), guildName,
		iconPrefix("dw_bot"), totalMembers, onlineMembers, voiceUsers, textChannels, voiceChannels, roleCount,
		iconPrefix("dw_ai"), strings.ToUpper(planTier), capFirst(rateMode), armedShields, pingMs, updatedUnix)

	return []interface{}{
		Container(ColorGraphite,
			Text(HeaderLine("LIVE CHANNEL STATUS")),
			Text(body),
		),
	}
}
