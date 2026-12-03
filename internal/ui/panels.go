package ui

import (
	"fmt"
	"strings"

	"darkwall-security-bot/internal/database"
)

func HeaderLine(sub string) string {
	return fmt.Sprintf("-# %s **DARKWALL • %s**", E("dw_shield"), strings.ToUpper(sub))
}

func BuildSecurityCenterV2(g *database.GuildConfig, planTier string) []interface{} {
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
			return fmt.Sprintf("%s **Enabled** • %s", E("dw_dot"), detail)
		}
		return fmt.Sprintf("%s Disabled • %s", E("dw_off"), detail)
	}

	aiState := "AI Off"
	if g.SecBadWordsAI {
		aiState = "AI On"
	}

	headerBlock := fmt.Sprintf("%s\n## %s Obsidian Aegis • Security Center\nSealed by the server password • checked on every action • no bypass\n**%d of 11 protections are on.**\nPress %s beside a protection to turn it on or off and change its settings (green = on).",
		HeaderLine("SECURITY"), E("dw_shield"), armed, E("dw_settings"))

	items := []interface{}{
		Text(headerBlock),
		Sep(true),
		Section(fmt.Sprintf("%s **Bad Words Protection**\n%s", E("dw_block"), stateLine(g.SecBadWords, fmt.Sprintf("%d words • %s", len(g.BadWordsList), aiState))), GearBtn("sec_open_badwords", g.SecBadWords)),
		Section(fmt.Sprintf("%s **Bot Protection**\n%s", E("dw_bot"), stateLine(g.SecBotProtection, fmt.Sprintf("%d allowed bots", len(g.AllowedBots)))), GearBtn("sec_open_bot", g.SecBotProtection)),
		Section(fmt.Sprintf("%s **URL Protection**\n%s", E("dw_link"), stateLine(g.SecURLProtection, fmt.Sprintf("%d allowed channels", len(g.AllowedURLChannels)))), GearBtn("sec_open_url", g.SecURLProtection)),
		Section(fmt.Sprintf("%s **Attachment Protection**\n%s", E("dw_logs"), stateLine(g.SecAttachmentProtection, fmt.Sprintf("%d allowed channels", len(g.AllowedAttachChannels)))), GearBtn("sec_open_attach", g.SecAttachmentProtection)),
		Section(fmt.Sprintf("%s **Spam Protection**\n%s", E("dw_clock"), stateLine(g.SecSpamProtection, fmt.Sprintf("%dm timeout", g.SpamTimeoutMin))), GearBtn("sec_open_spam", g.SecSpamProtection)),
		Section(fmt.Sprintf("%s **Webhook Protection**\n%s", E("dw_shield"), stateLine(g.SecWebhookProtection, fmt.Sprintf("%d allowed webhooks", len(g.AllowedWebhooks)))), GearBtn("sec_open_webhook", g.SecWebhookProtection)),
		Section(fmt.Sprintf("%s **Invite Protection**\n%s", E("dw_block"), stateLine(g.SecInviteProtection, fmt.Sprintf("%d allowed users", len(g.AllowedInviteUsers)))), GearBtn("sec_open_invite", g.SecInviteProtection)),
		Section(fmt.Sprintf("%s **Raiding Protection**\n%s", E("dw_dot"), stateLine(g.SecRaidProtection, fmt.Sprintf("%d/min trigger", g.RaidJoinThreshold))), GearBtn("sec_open_raid", g.SecRaidProtection)),
		Section(fmt.Sprintf("%s **Anti-Nuke**\n%s", E("dw_shield"), stateLine(g.SecAntiNuke, fmt.Sprintf("%d trusted users", len(g.AntiNukeWhitelist)))), GearBtn("sec_open_antinuke", g.SecAntiNuke)),
		Section(fmt.Sprintf("%s **Hierarchy Shield**\n%s", E("dw_crown"), stateLine(g.SecHierarchyShield, fmt.Sprintf("Ban %d • Kick %d/day", g.DailyBanLimit, g.DailyKickLimit))), GearBtn("sec_open_hierarchy", g.SecHierarchyShield)),
		Section(fmt.Sprintf("%s **Server Verification**\n%s", E("dw_shield"), stateLine(g.SecVerification, "member verify gate")), GearBtn("sec_open_verify", g.SecVerification)),
		Row(
			Btn("Rate Limits • Always on • "+strings.Title(g.RateLimitMode), "sec_open_ratelimit", BtnSuccess, "dw_clock"),
			Btn("", "sec_open_backup", BtnSecondary, "dw_database"),
		),
	}

	return []interface{}{Container(ColorGraphite, items...)}
}

func BuildSecurityModuleDetailV2(g *database.GuildConfig, mod, planTier string) []interface{} {
	statusText := func(on bool) string {
		if on {
			return fmt.Sprintf("%s **ARMED** — actively protecting this server", E("dw_dot"))
		}
		return fmt.Sprintf("%s **OFF** — press **Arm** to protect the server", E("dw_off"))
	}

	var items []interface{}
	items = append(items, Text(HeaderLine("SECURITY")))

	switch mod {
	case "badwords":
		aiStatus := fmt.Sprintf("%s **Off** — the word list alone protects the server", E("dw_off"))
		aiBtnLabel := "AI Mode: Off"
		aiBtnStyle := BtnSecondary
		if g.SecBadWordsAI {
			aiStatus = fmt.Sprintf("%s **On** — starts working when Bad Words Protection is on", E("dw_dot"))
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
			Text(fmt.Sprintf("## %s Bad Words Protection\n%s\n\n**Current Bad Words**\n%s\n\n%s **Timeout**\n**%d minutes** at the %d violation\nChange it with **Penalty**\n\n**How it works**\n◇ Messages containing bad words are deleted immediately\n◇ The member gets a warning, or the timeout shown above\n\n%s **AI Mode**\n%s\nOn: the AI also catches abuse the word list misses (disguised spellings, context) — same penalty.",
				E("dw_block"), statusText(g.SecBadWords), wordsText, E("dw_clock"), g.BadWordsTimeoutMin, g.BadWordsViolationAt, E("dw_ai"), aiStatus)),
			Sep(true),
			Row(
				Btn("Arm", "mod_arm_badwords", BtnSuccess, "dw_shield"),
				Btn("Off", "mod_off_badwords", BtnSecondary, "dw_off"),
				Btn("Block", "mod_add_badword", BtnSecondary, "dw_block"),
			),
			Row(
				Btn("Unblock", "mod_clear_badwords", BtnSecondary, "dw_off"),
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
			Text(fmt.Sprintf("## %s Bot Protection\n%s\n\n**Allowed Bots**\n%s\n\n%s **Timeout**\n**%d minutes**, at once\nChange it with **Penalty**\n\n**How it works**\n◇ Only bots in the allowed list can join\n◇ Unauthorized bots are kicked immediately\n◇ The member who added the bot gets the timeout shown above\n◇ Existing unauthorized bots are also kicked when enabled",
				E("dw_bot"), statusText(g.SecBotProtection), botsText, E("dw_clock"), g.BotTimeoutMin)),
			Sep(true),
			Row(
				Btn("Arm", "mod_arm_bot", BtnSuccess, "dw_shield"),
				Btn("Off", "mod_off_bot", BtnSecondary, "dw_off"),
				Btn("Allow", "mod_add_bot", BtnSecondary, "dw_bot"),
			),
			Row(
				Btn("Revoke", "mod_clear_bots", BtnSecondary, "dw_block"),
			),
			Row(
				Btn("Back", "sec_back_main", BtnSecondary, "dw_dot"),
				Btn("Penalty", "pen_open_bot", BtnSecondary, "dw_clock"),
			),
		)

	case "url":
		items = append(items,
			Text(fmt.Sprintf("## %s URL Protection\n%s\n\n**Allowed Channels**\n%d allowed channels (URLs blocked everywhere else)\n\n%s **Timeout**\n**%d minutes**, at once\nChange it with **Penalty**\n\n**How it works**\n◇ URLs are blocked in all channels except allowed ones\n◇ Messages with URLs are deleted immediately",
				E("dw_link"), statusText(g.SecURLProtection), len(g.AllowedURLChannels), E("dw_clock"), g.URLTimeoutMin)),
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
			Text(fmt.Sprintf("## %s Attachment Protection\n%s\n\n**Allowed Channels**\n%d allowed channels (Attachments blocked everywhere else)\n\n%s **Timeout**\n**%d minutes**, at once\nChange it with **Penalty**\n\n**How it works**\n◇ Attachments are blocked in all channels except allowed ones\n◇ Messages with attachments are deleted immediately",
				E("dw_logs"), statusText(g.SecAttachmentProtection), len(g.AllowedAttachChannels), E("dw_clock"), g.AttachTimeoutMin)),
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
			Text(fmt.Sprintf("## %s Spam Protection\n%s\n\n%s **Timeout**\n**%d minutes**, at once\nChange it with **Penalty**\n\n**How it works**\n◇ Detects 3+ messages sent within 3 seconds\n◇ Detects same message repeated within 5 seconds\n◇ Spam messages are deleted immediately\n◇ The member gets timed out automatically",
				E("dw_clock"), statusText(g.SecSpamProtection), E("dw_clock"), g.SpamTimeoutMin)),
			Sep(true),
			Row(
				Btn("Arm", "mod_arm_spam", BtnSuccess, "dw_shield"),
				Btn("Off", "mod_off_spam", BtnSecondary, "dw_off"),
			),
			Row(
				Btn("Back", "sec_back_main", BtnSecondary, "dw_dot"),
				Btn("Penalty", "pen_open_spam", BtnSecondary, "dw_clock"),
			),
		)

	case "webhook":
		items = append(items,
			Text(fmt.Sprintf("## %s Webhook Protection\n%s\n\n**Allowed Webhooks**\n%d webhooks allowed (all others deleted when enabled)\n\n%s **Timeout**\n**%d minutes**, at once\nChange it with **Penalty**\n\n**How it works**\n◇ Automatically scans all channels when a webhook is created/updated\n◇ Deletes unauthorized webhooks and punishes the creator",
				E("dw_shield"), statusText(g.SecWebhookProtection), len(g.AllowedWebhooks), E("dw_clock"), g.WebhookTimeoutMin)),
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
		offInv := "Not made yet — it is made when the protection is enabled (or with **Link**)"
		if g.OfficialInvite != "" {
			offInv = g.OfficialInvite
		}
		editSt := fmt.Sprintf("%s Off", E("dw_off"))
		if g.InviteEditProtection {
			editSt = fmt.Sprintf("%s On", E("dw_dot"))
		}
		items = append(items,
			Text(fmt.Sprintf("## %s Invite Protection\n%s\nTwo separate protections, each with its own switch — one never turns the other on.\nNormal Invite Protection: %s\nEdit Invite Link Protection: %s\n\n%s **Official invite link**\n%s\n\n**Allowed to create invites (%d)**\nThe server owner and I are always allowed",
				E("dw_block"), statusText(g.SecInviteProtection), statusText(g.SecInviteProtection), editSt, E("dw_link"), offInv, len(g.AllowedInviteUsers))),
			Sep(true),
			Row(UserSelect("mod_select_invite_users", "Search and tick members allowed to create invites...")),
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
			Text(fmt.Sprintf("## %s Raiding Protection\n%s\nStops waves of fake / self-bot accounts from joining and talking or playing audio in voice channels.\n\n**A new account is suspicious when**\n◇ **%d+ accounts join within 60 seconds** (a raid)\n◇ **3+ accounts with look-alike names** join together\n◇ The account is **younger than %d hour(s)**\n\n**What happens to it**\n◇ Server-muted in voice — at once if it is in a voice channel, otherwise the moment it joins one\n◇ It gets one DM: *\"Are you human?\"* with a **Verify** button",
				E("dw_dot"), statusText(g.SecRaidProtection), g.RaidJoinThreshold, g.RaidAccountAgeHr)),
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
			Text(fmt.Sprintf("## %s Raiding Protection — settings\nPick a value in each dropdown; it is saved at once.\n\n**Raid Threshold:** `%d accounts` within a minute\n**Account Age:** `%d hour(s)`",
				E("dw_settings"), g.RaidJoinThreshold, g.RaidAccountAgeHr)),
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
			Text(fmt.Sprintf("## %s Anti-Nuke • Sentinel\n%s\n\n**Response**\nRe-inviting me without Administrator while I'm here -> **BAN**\nEvery other violation -> **%s** and the damage is undone\n\n**Modules • 46 of 46 on**\nChannels • categories • roles • members • bots • apps • integrations • webhooks • emojis • stickers • server • events • invites • purges • AutoMod • soundboard • onboarding\n*Mass limits (3 in 10 s) stop allowlisted users too*\n\n**Allowlist • %d** trusted users",
				E("dw_shield"), statusText(g.SecAntiNuke), strings.ToUpper(g.AntiNukePunishment), len(g.AntiNukeWhitelist))),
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
			Text(fmt.Sprintf("## %s Anti-Nuke — 46 Sentinel Protections\nEvery protection is **ON** while Anti-Nuke is armed:\n\n◇ `Anti-Channel Create / Delete / Update` • `Anti-Mass Channel`\n◇ `Anti-Role Create / Delete / Update` • `Anti-Mass Role`\n◇ `Member Update Protection` • `Dangerous Permissions Guard`\n◇ `Anti-Bot Add` • `Anti-Bot Spam` • `Anti-Integration`\n◇ `Anti-Webhook Create / Delete / Update` • `Anti-Mass Webhook`\n◇ `Anti-Emoji & Sticker Create / Delete / Update`\n◇ `Anti-Guild Update` • `Anti-Kick` • `Anti-Ban` • `Anti-Mass Ban`\n◇ `Mass Ban Recovery` • `Anti-Unban` • `Anti-Member Prune` • `Anti-Bulk Delete`\n◇ `Anti-Event Create / Delete / Update` • `Anti-Dangerous Invite`\n◇ `Anti-External App Spam` • `Anti-@everyone Dangerous Permission`\n◇ `Anti-Mass Kick` • `Anti-Mass Disconnect / Move` • `Anti-AutoMod / Soundboard / Onboarding`",
				E("dw_shield"))),
			Sep(true),
			Row(Btn("Back", "sec_open_antinuke", BtnSecondary, "dw_dot")),
		)

	case "hierarchy":
		pauseLabel := "Pause Commands"
		if g.HierarchyPaused {
			pauseLabel = "Resume Commands"
		}
		items = append(items,
			Text(fmt.Sprintf("## %s Hierarchy Shield\n%s\nEvery member shares one role above the admins: Discord then lets no admin ban, kick, time out or rename anyone — not even 500 ticked at once.\nModeration goes through my commands, with daily limits.\n\n**Daily limits per moderator**\nBan **%d** • Kick **%d** • Timeout **%d**\nOver a limit -> Server Owner gets an instant DM alert\n\n**Commands**\n`/ban` `/kick` `/timeout`",
				E("dw_crown"), statusText(g.SecHierarchyShield), g.DailyBanLimit, g.DailyKickLimit, g.DailyTimeoutLimit)),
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
			Text(fmt.Sprintf("## %s Server Verification\n%s\nUnverified members see only `#verify`. Pressing **Verify** gives the empty Verified role, which opens every channel `@everyone` could see.\n\n**Verified Role:** %s",
				E("dw_shield"), statusText(g.SecVerification), roleTag(g.VerifiedRole))),
			Sep(true),
			Row(RoleSelect("mod_select_verify_role", "Select Verified Role...")),
			Row(
				Btn("Arm", "mod_arm_verify", BtnSuccess, "dw_shield"),
				Btn("Off", "mod_off_verify", BtnSecondary, "dw_off"),
				Btn(staffLabel, "mod_toggle_autostaff", staffStyle, "dw_crown"),
			),
			Row(Btn("Back", "sec_back_main", BtnSecondary, "dw_dot")),
		)

	case "ratelimit":
		items = append(items,
			Text(fmt.Sprintf("## %s Rate Limits\n%s **ALWAYS ON** — every command, button, menu and form has its own limit.\n\n**Strictness:** `%s`\n◇ `!help`: 3 per 1 min\n◇ `Info commands`: 5 per 30s\n◇ `!clear`: 3 per 30s\n◇ `Voice (whole server)`: 2 per 30s\n◇ `!serverlock` / `!unlock`: 1 per 1 min\n◇ `/ban` `/kick` `/timeout`: 6 per 30s\n◇ `Panels`: 4 per 30s\n\n**Owner allowance**\nOn — you (the server owner) get double the per-person allowance.",
				E("dw_clock"), E("dw_dot"), strings.Title(g.RateLimitMode))),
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
			Text(fmt.Sprintf("## %s Backup & Restore\nSave the server's structure once it is set up the way you want. If someone changes it while DARKWALL is offline or removed, **Restore** puts it back: roles, categories, channels, permissions, server settings and emojis.\n\n**What Discord does not allow**\n◇ Messages, threads, forum posts and pins of deleted channels cannot come back\n◇ Roles above DARKWALL's highest role cannot be changed — keep DARKWALL's role at the top",
				E("dw_database"))),
			Sep(true),
			Row(
				Btn("Save Backup", "sec_backup_1", BtnSuccess, "dw_database"),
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
		Text(fmt.Sprintf("## %s %s Protection — Timeout\nMembers who violate this protection are timed out automatically.\n\n**Current Timeout:** `%d minutes`",
			E("dw_clock"), strings.Title(mod), curMin)),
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

func BuildSetupV2(g *database.GuildConfig) []interface{} {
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

	headerBlock := fmt.Sprintf("%s\n## %s Server Setup\nEverything the bot can do for this server.\nPress %s beside a feature to set it up or change it (green = set up).",
		HeaderLine("SECURITY"), E("dw_settings"), E("dw_settings"))

	items := []interface{}{
		Text(headerBlock),
		Sep(true),
		Section(fmt.Sprintf("%s **Welcome**\n%s", E("dw_dot"), chLabel(g.WelcomeChannel, "Greet new members in a channel and by DM")), GearBtn("setup_open_welcome", g.WelcomeChannel != "")),
		Section(fmt.Sprintf("%s **Goodbye**\n%s", E("dw_off"), chLabel(g.GoodbyeChannel, "Say farewell when a member leaves")), GearBtn("setup_open_goodbye", g.GoodbyeChannel != "")),
		Section(fmt.Sprintf("%s **Invite Tracking**\n%s", E("dw_link"), chLabel(g.InviteTrackingChannel, "Show who invited each new member")), GearBtn("setup_open_invites", g.InviteTrackingChannel != "")),
		Section(fmt.Sprintf("%s **Drag Me**\n%s", E("dw_bot"), func() string {
			if g.DragMeEnabled {
				return "Enabled • Let members move themselves between voice channels"
			}
			return "Let members move themselves between voice channels"
		}()), GearBtn("setup_toggle_dragme", g.DragMeEnabled)),
		Section(fmt.Sprintf("%s **AFK Detection**\n%s", E("dw_clock"), chLabel(g.AFKChannel, "Move self-deafened people to an AFK channel (never bots)")), GearBtn("setup_open_afk", g.AFKChannel != "")),
		Section(fmt.Sprintf("%s **Temp Voice Channels**\n%s", E("dw_bot"), chLabel(g.TempVCTrigger, "Join-to-create personal voice channels")), GearBtn("setup_open_tempvc", g.TempVCTrigger != "")),
		Section(fmt.Sprintf("%s **Mention DM**\n%s", E("dw_ai"), func() string {
			if g.MentionDM {
				return "Enabled • DM members when they are mentioned"
			}
			return "Disabled • DM members when they are mentioned"
		}()), GearBtn("setup_toggle_mentiondm", g.MentionDM)),
		Section(fmt.Sprintf("%s **Logs**\n%s", E("dw_logs"), chLabel(g.ServerLogChannel, "Ban, role, voice and deleted-message logs")), GearBtn("setup_open_logs", g.ServerLogChannel != "")),
		Section(fmt.Sprintf("%s **Nickname Prefix / Suffix**\n%s", E("dw_crown"), func() string {
			if g.NickPrefix != "" || g.NickSuffix != "" {
				return fmt.Sprintf("Active • `%s` / `%s`", g.NickPrefix, g.NickSuffix)
			}
			return "Add a prefix or suffix to every member's nickname"
		}()), GearBtn("setup_open_nick", g.NickPrefix != "" || g.NickSuffix != "")),
		Section(fmt.Sprintf("%s **Common Role**\n%s", E("dw_shield"), roleLabel(g.CommonRole, "One empty role every member gets (zero permissions)")), GearBtn("setup_open_commonrole", g.CommonRole != "")),
		Section(fmt.Sprintf("%s **Tickets**\n%s", E("dw_database"), chLabel(g.TicketCategory, "Private support tickets with staff roles, logs and transcripts")), GearBtn("setup_open_tickets", g.TicketCategory != "")),
		Row(
			Btn("Admin Role Approval • Set up", "setup_open_adminrole", BtnSecondary, "dw_crown"),
			Btn("Bot Profile • Set up", "setup_open_profile", BtnSecondary, "dw_bot"),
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
			Text(fmt.Sprintf("## %s Welcome — choose a channel\nPick the text channel where welcome messages will be sent.\n\n**Channel:** %s\n**Message:** `%s`",
				E("dw_dot"), chTag(g.WelcomeChannel), g.WelcomeMessage)),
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
			Text(fmt.Sprintf("## %s Goodbye — choose a channel\nPick the text channel where goodbye messages will be sent.\n\n**Channel:** %s",
				E("dw_off"), chTag(g.GoodbyeChannel))),
			Sep(true),
			Row(ChannelSelect("set_ch_goodbye", "Select a channel", []int{0, 5})),
			Row(
				Btn("Disable", "setup_off_goodbye", BtnDanger, "dw_off"),
				Btn("Back", "setup_back_main", BtnSecondary, "dw_dot"),
			),
		)
	case "invites":
		items = append(items,
			Text(fmt.Sprintf("## %s Invite Tracking — choose a channel\nPick the channel to log who invited each new member.\n\n**Channel:** %s",
				E("dw_link"), chTag(g.InviteTrackingChannel))),
			Sep(true),
			Row(ChannelSelect("set_ch_invites", "Select a channel", []int{0, 5})),
			Row(
				Btn("Disable", "setup_off_invites", BtnDanger, "dw_off"),
				Btn("Back", "setup_back_main", BtnSecondary, "dw_dot"),
			),
		)
	case "afk":
		items = append(items,
			Text(fmt.Sprintf("## %s AFK — choose the AFK voice channel\nPick the voice channel that self-deafened members are moved to.\n\n**Channel:** %s",
				E("dw_clock"), chTag(g.AFKChannel))),
			Sep(true),
			Row(ChannelSelect("set_ch_afk", "Select a channel", []int{2})),
			Row(
				Btn("Disable", "setup_off_afk", BtnDanger, "dw_off"),
				Btn("Back", "setup_back_main", BtnSecondary, "dw_dot"),
			),
		)
	case "tempvc":
		items = append(items,
			Text(fmt.Sprintf("## %s Select Temp VC Channels\nTick the voice channels that will act as **Join to Create** channels.\n\n**Trigger VC:** %s",
				E("dw_bot"), chTag(g.TempVCTrigger))),
			Sep(true),
			Row(ChannelSelect("set_ch_tempvc", "Select channels", []int{2})),
			Row(
				Btn("Done", "setup_back_main", BtnSuccess, "dw_shield"),
				Btn("Disable", "setup_off_tempvc", BtnDanger, "dw_off"),
			),
		)
	case "logs":
		items = append(items,
			Text(fmt.Sprintf("## %s Logs Configuration\nChoose which log type you want to configure:\n\n◇ **Ban Log** • %s\n◇ **Role Log** • %s\n◇ **VC Log** • %s\n◇ **Message Log** • %s\n◇ **Server Logs** • %s",
				E("dw_logs"), chTag(g.BanLogChannel), chTag(g.RoleLogChannel), chTag(g.VCLogChannel), chTag(g.MsgLogChannel), chTag(g.ServerLogChannel))),
			Sep(true),
			Row(ChannelSelect("set_ch_all_logs", "Select a channel for all logs...", []int{0, 5})),
			Row(
				Btn("Disable Logs", "setup_off_logs", BtnDanger, "dw_off"),
				Btn("Back", "setup_back_main", BtnSecondary, "dw_dot"),
			),
		)
	case "nick":
		items = append(items,
			Text(fmt.Sprintf("## %s Nickname Configuration\n**Set Prefix / Suffix:** Add text before and/or after everyone's name\n\n◇ **Prefix:** `%s`\n◇ **Suffix:** `%s`",
				E("dw_crown"), orNotSet(g.NickPrefix), orNotSet(g.NickSuffix))),
			Sep(true),
			Row(
				Btn("Tag", "setup_modal_nick", BtnSecondary, "dw_crown"),
				Btn("Clear", "setup_clear_nick", BtnDanger, "dw_off"),
				Btn("Back", "setup_back_main", BtnSecondary, "dw_dot"),
			),
		)
	case "commonrole":
		items = append(items,
			Text(fmt.Sprintf("## %s Common Role\nOne empty role (zero permissions) that every member gets when they join.\n\n**Current:** %s",
				E("dw_shield"), roleTag(g.CommonRole))),
			Sep(true),
			Row(RoleSelect("set_role_common", "Select Common Role...")),
			Row(
				Btn("Disable", "setup_off_commonrole", BtnDanger, "dw_off"),
				Btn("Back", "setup_back_main", BtnSecondary, "dw_dot"),
			),
		)
	case "tickets":
		items = append(items,
			Text(fmt.Sprintf("## %s Tickets • Setup\nPrivate support channels for this server.\n\n◇ **Category** • %s\n◇ **Staff** • %s\n◇ **One per member** • %s",
				E("dw_database"), chTag(g.TicketCategory), roleTag(g.TicketStaffRole), func() string {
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
			Text(fmt.Sprintf("## %s Admin Role Approval\nSelect an Admin Role allowed to access DARKWALL settings with the server password.\n\n**Approved Role:** %s",
				E("dw_crown"), roleTag(g.AdminApprovalRole))),
			Sep(true),
			Row(RoleSelect("set_role_admin", "Select Admin Role...")),
			Row(Btn("Back", "setup_back_main", BtnSecondary, "dw_dot")),
		)
	case "profile":
		items = append(items,
			Text(fmt.Sprintf("## %s Bot Profile\nCustomize DARKWALL's profile picture and banner:\n◇ `!setavatar <image_url>`\n◇ `!setbanner <image_url>`",
				E("dw_bot"))),
			Sep(true),
			Row(Btn("Back", "setup_back_main", BtnSecondary, "dw_dot")),
		)
	}

	return []interface{}{Container(ColorGraphite, items...)}
}

func BuildHelpV2(page, ownerID, supportInvite, botInvite string) []interface{} {
	var body string
	switch page {
	case "slash":
		body = fmt.Sprintf("## %s Slash Commands\nType `/` to use them. %s = needs the server password.\n\n**Configure**\n`/setup` %s — every server feature\n`/security` %s — protections and Anti-Nuke\n`/reset` — reset server password (owner)\n`/security_status` — what is on right now\n\n**Password & Licensing**\n`/createpassword` — create or change (owner)\n`/plans` — view BOT ONLY & BOT + AI pricing\n`/redeem` — activate server license key\n`/setapikey` — set Groq/Gemini API key\n\n**Moderation (Hierarchy Shield)**\n`/ban` `/kick` `/timeout` — I act for you, with daily limits",
			E("dw_shield"), E("dw_settings"), E("dw_settings"), E("dw_settings"))
	case "prefix1":
		body = fmt.Sprintf("## %s Prefix Commands • Voice\n`vc` = only your voice channel • `all` = every voice channel. Your command goes after 10 s, my reply after 50 s.\n\n**Mute & deafen**\n`!muteall` `!ma` — mute everyone\n`!unmuteall` `!uma` — unmute everyone\n`!deafenall` `!da` — deafen everyone\n`!undeafenall` `!uda` — undeafen everyone\n`!mutevc` `!mvc` — mute your channel\n`!unmutevc` `!umv` — unmute your channel\n`!deafenvc` `!dvc` — deafen your channel\n`!undeafenvc` `!udv` — undeafen your channel\n\n**Move & disconnect**\n`!moveall` `!mva` • `!movevc` `!mvv`\n`!disconnectall` `!dca` • `!disconnectvc` `!dvv`\n`!vcinfo` `!vci` • `@DARKWALL` — join/leave VC",
			E("dw_bot"))
	case "prefix2":
		body = fmt.Sprintf("## %s Prefix Commands • Server\nModeration, info and owner commands.\n\n**Moderation**\n`!clear` `!cl` — delete messages (`!clear 20`)\n`!serverlock` `!sl` — lock every channel\n`!unlock` `!ul` — lift the lockdown\n\n**Info**\n`!serverinfo` `!si` • `!userinfo` `!ui` • `!avatar` `!av` • `!admins` `!adm` • `!ping` `!p` • `!help` `!h`\n\n**Developer (`Error` — Works in Server & Direct DM)**\n`!genkey <days> <basic|ai>` • `!grantfriend <guild_id>` • `!grantowner <guild_id>` • `!revokekey` • `!servers` • `!status`",
			E("dw_settings"))
	case "features":
		body = fmt.Sprintf("## %s Features\nEverything here is set up in `/setup`.\n\n**Members**\n**Welcome / Goodbye** — channel message + DM\n**Invite tracking** — who invited each member\n**Nickname tag** — prefix / suffix on every nickname\n**Mention DMs** — a DM when you are mentioned\n**Tickets** — private support channels, staff roles\n\n**Voice**\n**Temp voice channels** — join-to-create, auto-deleted\n**Drag Me** — move yourself between channels\n**AFK** — deafened people moved to the AFK channel\n\n**Logs & profile**\n**Logs** — bans, roles, voice, deleted messages, Server Logs",
			E("dw_crown"))
	case "aegis":
		body = fmt.Sprintf("## %s Obsidian Aegis\nDARKWALL's security core — layered, sealed and always watching.\n\n**Sealed settings**\nEvery change needs the server password — the owner and admins too. No bypass, no back door.\n5 wrong tries -> 10-minute lockout and the owner is alerted • bcrypt-hashed\n\n**Sentinel Anti-Nuke**\n46 modules read the audit log the moment it changes: the attacker is kicked/banned and the damage undone.\n\n**Zero-trust**\nUnauthorized users can't switch it off, edit it or slip past it — every restriction is checked again on every action.",
			E("dw_shield"))
	case "security":
		body = fmt.Sprintf("## %s Security\nEverything here is in `/security` (owner, password).\n\n**Protections**\n%s **Bad words** — blocked words & AI filter deleted\n%s **Bots** — unapproved bots removed\n%s **Links • Files** — only in allowed channels\n%s **Spam** — floods and repeats deleted\n%s **Webhooks** — unapproved webhooks deleted\n%s **Invites** — only the official link\n%s **Raids** — new accounts muted until they verify\n\n**Anti-Nuke • Sentinel**\n46 modules, instant BAN/KICK + undo • re-inviting me without Administrator = BAN",
			E("dw_ai"), E("dw_block"), E("dw_bot"), E("dw_link"), E("dw_clock"), E("dw_shield"), E("dw_block"), E("dw_dot"))
	case "password":
		body = fmt.Sprintf("## %s Password\nOne server password guards every settings change.\n\n**Asked from everyone, every time**\n`/setup` • `/security` • `/reset`\nThe owner and admins too — there is no bypass\n\n**Manage**\n`/createpassword` — create, or change\n`/reset` — owner resets password\n\n**Guarding**\n5 wrong tries in 10 min -> locked out 10 min, owner told • stored with bcrypt",
			E("dw_crown"))
	default:
		page = "home"
		body = fmt.Sprintf("## %s DARKWALL • Help Center\nPick a page from the menu below.\n\n**Pages**\n%s **Slash commands** — setup, security, reset, password\n%s **Prefix commands** — voice moderation, lockdown, info\n%s **Features** — welcome, logs, voice\n%s **Obsidian Aegis** — the security core\n%s **Security** — protections, Anti-Nuke, timeouts\n%s **Password** — who must enter it and when\n\n**Start here**\n`/redeem` -> `/createpassword` -> `/security` -> arm Anti-Nuke -> `/setup`",
			E("dw_dot"), E("dw_shield"), E("dw_bot"), E("dw_crown"), E("dw_database"), E("dw_ai"), E("dw_settings"))
	}

	sel := StringSelect("help_menu_select", "Select a help page to view...", []map[string]interface{}{
		SelectOpt("Home", "Back to the main help page", "home", "dw_dot", page == "home"),
		SelectOpt("Slash Commands", "Configuration commands (/setup, /security, etc.)", "slash", "dw_shield", page == "slash"),
		SelectOpt("Prefix Commands (1/2)", "Voice moderation commands (!muteall, etc.)", "prefix1", "dw_bot", page == "prefix1"),
		SelectOpt("Prefix Commands (2/2)", "!clear, !serverlock, !serverinfo & Owner", "prefix2", "dw_settings", page == "prefix2"),
		SelectOpt("Features", "Detailed feature explanations", "features", "dw_crown", page == "features"),
		SelectOpt("Obsidian Aegis", "The security core", "aegis", "dw_database", page == "aegis"),
		SelectOpt("Security", "Security & protection features", "security", "dw_ai", page == "security"),
		SelectOpt("Password System", "Admin authentication info", "password", "dw_settings", page == "password"),
	})

	btnRow := []interface{}{
		Btn("", "help_close_btn", BtnDanger, "dw_block"),
		LinkBtn("Contact Developer (Error)", fmt.Sprintf("https://discord.com/users/%s", ownerID), "dw_crown"),
	}
	if strings.TrimSpace(supportInvite) != "" {
		btnRow = append(btnRow, LinkBtn("Support Server", supportInvite, "dw_shield"))
	}

	items := []interface{}{
		Text(HeaderLine("SECURITY")),
		Text(body),
		Text(fmt.Sprintf("-# %s • Developer: Error", strings.Title(page))),
		Row(sel),
		Row(btnRow...),
	}
	return []interface{}{Container(ColorGraphite, items...)}
}

func BuildLockedV2(guildName, ownerID, supportInvite string) []interface{} {
	body := fmt.Sprintf("## %s DARKWALL • Server Locked\n**%s** does not have an active **DARKWALL** license.\n\n**How to Activate**\n◇ View plans with `/plans` (`BOT ONLY` or `BOT + AI`)\n◇ Click **Contact Developer (Error)** below to buy your key\n◇ Run `/redeem <LICENSE_KEY>` to unlock all 11 shields",
		E("dw_block"), guildName)

	btns := []interface{}{
		LinkBtn("Contact Developer (Error)", fmt.Sprintf("https://discord.com/users/%s", ownerID), "dw_crown"),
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

func BuildPlansV2(basicPrice, aiPrice, upi, paypal, ownerID string) []interface{} {
	body := fmt.Sprintf("## %s DARKWALL • Commercial Plans\n\n%s **PLAN 1: BOT ONLY — `%s`**\n◇ Sentinel Anti-Nuke (46 Modules) + Auto-Recovery\n◇ Anti-Raid, Bot, Webhook, Invite & Spam Shields\n◇ Hierarchy Shield, Bcrypt Password Gate & Backup Vault\n\n%s **PLAN 2: BOT + AI — `%s`**\n◇ Everything in **BOT ONLY**\n◇ **AI Abuse & Obfuscation Filter** Unlocked (Dedicated API Key included)\n\n%s **Payment Methods**\n◇ **UPI (India):** `%s`\n◇ **PayPal (Global):** `%s`\n\n*Send payment screenshot in DM to Developer **Error** to receive your key instantly.*",
		E("dw_crown"), E("dw_shield"), basicPrice, E("dw_ai"), aiPrice, E("dw_database"), upi, paypal)

	return []interface{}{
		Container(ColorGraphite,
			Text(HeaderLine("COMMERCIAL")),
			Text(body),
			Sep(true),
			Row(LinkBtn("Contact Developer (Error)", fmt.Sprintf("https://discord.com/users/%s", ownerID), "dw_crown")),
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

// BuildBotAddedV2 is the first-run confirmation sent to a server owner.
func BuildBotAddedV2(guildName, botName, botOwnerID string) []interface{} {
	body := fmt.Sprintf("## %s Thank you for adding %s\nI'm now connected to **%s**. Thanks for trusting me with your server's security.\n\n**One quick step:** move my role to the top of your server role list so I can manage roles and members below it.\n\n**How to do it**\n1. Open **Server Settings → Roles**\n2. Move **%s** above the roles you want me to manage\n3. Press **Save Changes**\n\n**Need help?** Contact <@%s> or use `/help` in your server.", E("dw_shield"), botName, guildName, botName, botOwnerID)
	return []interface{}{Container(ColorGraphite,
		Text(HeaderLine("SECURITY")),
		Text(body),
		Sep(true),
		Row(
			Btn("Dashboard", "welcome_dashboard_soon", BtnSecondary, "dw_link"),
			Btn("Support Server", "welcome_support_soon", BtnSecondary, "dw_shield"),
		),
	)}
}

// BuildOwnerGuildNoticeV2 is the private audit notification sent to the bot owner.
func BuildOwnerGuildNoticeV2(guildName, guildID, guildOwnerID, botName string, memberCount int) []interface{} {
	body := fmt.Sprintf("## %s Added to a new server\n**Bot:** %s\n**Server:** %s (`%s`)\n**Server owner:** <@%s> (`%s`)\n**Members:** `%d`\n\nThe server-owner welcome DM was attempted automatically.", E("dw_bot"), botName, guildName, guildID, guildOwnerID, guildOwnerID, memberCount)
	return []interface{}{Container(ColorGraphite, Text(HeaderLine("OWNER ALERT")), Text(body))}
}
