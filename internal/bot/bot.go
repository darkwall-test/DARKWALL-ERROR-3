package bot

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"darkwall-security-bot/internal/commands"
	"darkwall-security-bot/internal/config"
	"darkwall-security-bot/internal/database"
	"darkwall-security-bot/internal/security"
	"darkwall-security-bot/internal/ui"

	"github.com/bwmarrin/discordgo"
)

type DarkwallBot struct {
	Session *discordgo.Session
	Cfg     *config.Config
	Store   *database.Store
	Sec     *security.Engine
}

func New(cfg *config.Config, store *database.Store) (*DarkwallBot, error) {
	dg, err := discordgo.New("Bot " + cfg.DiscordToken)
	if err != nil {
		return nil, err
	}

	dg.Identify.Intents = discordgo.IntentsGuilds |
		discordgo.IntentsGuildMembers |
		discordgo.IntentsGuildBans |
		discordgo.IntentsGuildWebhooks |
		discordgo.IntentsGuildVoiceStates |
		discordgo.IntentsGuildMessages |
		discordgo.IntentsDirectMessages |
		discordgo.IntentMessageContent

	secEngine := security.NewEngine(store, cfg.BotOwnerID, cfg.ManagedAIKey)

	b := &DarkwallBot{Session: dg, Cfg: cfg, Store: store, Sec: secEngine}
	b.registerHandlers()
	return b, nil
}

func (b *DarkwallBot) Start() error {
	if err := b.Session.Open(); err != nil {
		return err
	}
	b.SyncApplicationEmojis()

	if _, err := b.Session.ApplicationCommandBulkOverwrite(b.Session.State.User.ID, "", commands.SlashDefinitions()); err != nil {
		log.Printf("[SLASH SYNC WARNING] %v", err)
	} else {
		log.Println("[DARKWALL] Global slash commands synced")
	}

	go b.startStatusRotator()
	go b.startChannelStatusUpdater()
	return nil
}

func (b *DarkwallBot) startStatusRotator() {
	idx := 0
	for {
		statuses := b.Store.Global.Statuses
		interval := b.Store.Global.StatusIntervalSec
		if interval < 5 {
			interval = 10
		}
		presence := b.Store.Global.StatusPresence
		if presence == "" {
			presence = "dnd"
		}
		if len(statuses) > 0 {
			item := statuses[idx%len(statuses)]
			idx++
			serverCount := len(b.Session.State.Guilds)
			text := strings.ReplaceAll(item.Text, "{servers}", strconv.Itoa(serverCount))
			statusLine := strings.TrimSpace(item.Emoji + " " + text)
			_ = b.Session.UpdateStatusComplex(discordgo.UpdateStatusData{
				Status:     presence,
				Activities: []*discordgo.Activity{{Name: "Custom Status", Type: discordgo.ActivityTypeCustom, State: statusLine}},
			})
		}
		time.Sleep(time.Duration(interval) * time.Second)
	}
}

func (b *DarkwallBot) registerHandlers() {
	s := b.Session

	s.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		log.Printf("DARKWALL • SECURITY PRO V2 Online as %s | Developer: Error", r.User.String())
	})

	s.AddHandler(func(s *discordgo.Session, ic *discordgo.InteractionCreate) {
		if ic == nil || ic.Interaction == nil {
			return
		}
		rawBytes, err := json.Marshal(ic.Interaction)
		if err != nil {
			return
		}
		go commands.HandleRawInteraction(s, rawBytes, b.Store, b.Sec, b.Cfg)
	})

	s.AddHandler(func(s *discordgo.Session, g *discordgo.GuildCreate) {
		for _, bl := range b.Store.Global.BlacklistedGuilds {
			if g.ID == bl {
				_ = s.GuildLeave(g.ID)
				return
			}
		}

		gc := b.Store.GetGuild(g.ID)
		if g.OwnerID == b.Cfg.BotOwnerID {
			if gc.PlanTier != "owner" {
				gc.PlanTier = "owner"
				b.Store.SaveGuild(gc)
			}
		}

		if !b.Store.HasAnnouncedGuild(g.ID) {
			b.Store.MarkGuildAnnounced(g.ID)

			if dm, err := s.UserChannelCreate(b.Cfg.BotOwnerID); err == nil {
				desc := fmt.Sprintf("**Server:** %s (`%s`)\n**Server Owner:** <@%s> (`%s`)\n**Members:** `%d`\n**License Status:** `%s`",
					g.Name, g.ID, g.OwnerID, g.OwnerID, g.MemberCount, strings.ToUpper(gc.PlanTier))
				_, _ = ui.SendV2ChannelMessage(s.Token, dm.ID, ui.BuildStatusCardV2(ui.E("dw_bot")+" DARKWALL Added to New Server", desc, ui.ColorGraphite))
			}

			if g.OwnerID != "" && g.OwnerID != b.Cfg.BotOwnerID {
				if ownerDM, err := s.UserChannelCreate(g.OwnerID); err == nil {
					_, _ = ui.SendV2ChannelMessage(s.Token, ownerDM.ID, ui.BuildLockedV2(g.Name, b.Cfg.BotOwnerID, b.Store.Global.SupportInvite, b.Cfg.DashboardURL))
				}
			}

			if licensed, _ := b.Store.IsGuildLicensed(g.ID, g.OwnerID, b.Cfg.BotOwnerID); !licensed {
				for _, ch := range g.Channels {
					if ch.Type == discordgo.ChannelTypeGuildText {
						if _, err := ui.SendV2ChannelMessage(s.Token, ch.ID, ui.BuildLockedV2(g.Name, b.Cfg.BotOwnerID, b.Store.Global.SupportInvite, b.Cfg.DashboardURL)); err == nil {
							break
						}
					}
				}
			}
		}
	})

	s.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author == nil || m.Author.Bot {
			return
		}
		if m.GuildID != "" {
			if b.Sec.InspectMessage(s, m) {
				return
			}
			g := b.Store.GetGuild(m.GuildID)
			if g.MentionDM && len(m.Mentions) > 0 {
				link := fmt.Sprintf("https://discord.com/channels/%s/%s/%s", m.GuildID, m.ChannelID, m.ID)
				for _, u := range m.Mentions {
					if u.Bot || u.ID == m.Author.ID {
						continue
					}
					if dm, err := s.UserChannelCreate(u.ID); err == nil {
						desc := fmt.Sprintf("**Mentioned by:** <@%s>\n**Channel:** <#%s>\n[Jump to Message](%s)", m.Author.ID, m.ChannelID, link)
						_, _ = ui.SendV2ChannelMessage(s.Token, dm.ID, ui.BuildStatusCardV2(ui.E("dw_ai")+" You Were Mentioned", desc, ui.ColorGraphite))
					}
				}
			}
		}
		commands.HandlePrefixCommand(s, m, b.Store, b.Sec, b.Cfg)
	})

	s.AddHandler(func(s *discordgo.Session, m *discordgo.MessageDelete) {
		if m.GuildID == "" || m.BeforeDelete == nil || m.BeforeDelete.Author == nil || m.BeforeDelete.Author.Bot {
			return
		}
		g := b.Store.GetGuild(m.GuildID)
		if g.MsgLogChannel != "" {
			desc := fmt.Sprintf("**Author:** <@%s>\n**Channel:** <#%s>\n**Content:** %s", m.BeforeDelete.Author.ID, m.ChannelID, m.BeforeDelete.Content)
			_, _ = ui.SendV2ChannelMessage(s.Token, g.MsgLogChannel, ui.BuildStatusCardV2(ui.E("dw_logs")+" Message Deleted", desc, ui.ColorGraphite))
		}
	})

	s.AddHandler(func(s *discordgo.Session, m *discordgo.GuildMemberAdd) {
		b.Sec.InspectMemberJoin(s, m)
	})

	s.AddHandler(func(s *discordgo.Session, m *discordgo.GuildMemberRemove) {
		g := b.Store.GetGuild(m.GuildID)
		if g.GoodbyeChannel != "" {
			txt := strings.ReplaceAll(g.GoodbyeMessage, "{member}", m.User.Username)
			_, _ = ui.SendV2ChannelMessage(s.Token, g.GoodbyeChannel, ui.BuildStatusCardV2(ui.E("dw_off")+" Member Left", txt, ui.ColorGraphite))
		}
	})

	s.AddHandler(func(s *discordgo.Session, vs *discordgo.VoiceStateUpdate) {
		g := b.Store.GetGuild(vs.GuildID)
		if g.VCLogChannel != "" {
			if vs.BeforeUpdate == nil && vs.ChannelID != "" {
				_, _ = ui.SendV2ChannelMessage(s.Token, g.VCLogChannel, ui.BuildStatusCardV2(ui.E("dw_bot")+" Voice Joined", fmt.Sprintf("<@%s> joined <#%s>.", vs.UserID, vs.ChannelID), ui.ColorGraphite))
			} else if vs.BeforeUpdate != nil && vs.ChannelID == "" {
				_, _ = ui.SendV2ChannelMessage(s.Token, g.VCLogChannel, ui.BuildStatusCardV2(ui.E("dw_off")+" Voice Left", fmt.Sprintf("<@%s> left <#%s>.", vs.UserID, vs.BeforeUpdate.ChannelID), ui.ColorGraphite))
			}
		}

		if vs.ChannelID != "" && vs.ChannelID == g.TempVCTrigger {
			if user, err := s.User(vs.UserID); err == nil {
				ch, err := s.GuildChannelCreateComplex(vs.GuildID, discordgo.GuildChannelCreateData{
					Name:     "VC • " + user.Username,
					Type:     discordgo.ChannelTypeGuildVoice,
					ParentID: g.TempVCCategory,
				})
				if err == nil {
					b.Sec.TrackTempVC(ch.ID)
					_ = s.GuildMemberMove(vs.GuildID, vs.UserID, &ch.ID)
				}
			}
		}

		if vs.BeforeUpdate != nil && vs.BeforeUpdate.ChannelID != "" && b.Sec.IsTempVC(vs.BeforeUpdate.ChannelID) {
			if guild, err := s.State.Guild(vs.GuildID); err == nil {
				occupied := false
				for _, state := range guild.VoiceStates {
					if state.ChannelID == vs.BeforeUpdate.ChannelID {
						occupied = true
						break
					}
				}
				if !occupied {
					_, _ = s.ChannelDelete(vs.BeforeUpdate.ChannelID)
					b.Sec.UntrackTempVC(vs.BeforeUpdate.ChannelID)
				}
			}
		}

		if vs.SelfDeaf && g.AFKChannel != "" && vs.ChannelID != "" && vs.ChannelID != g.AFKChannel {
			if user, err := s.User(vs.UserID); err == nil && !user.Bot {
				_ = s.GuildMemberMove(vs.GuildID, vs.UserID, &g.AFKChannel)
			}
		}
	})

	s.AddHandler(func(s *discordgo.Session, c *discordgo.ChannelDelete) {
		b.Sec.ClearTicketByChannel(c.ID)
		executor := fetchLatestAuditExecutor(s, c.GuildID, discordgo.AuditLogActionChannelDelete)
		b.Sec.TrackNukeAction(s, c.GuildID, executor, "CHANNEL_DELETE", func() {
			_, _ = s.GuildChannelCreateComplex(c.GuildID, discordgo.GuildChannelCreateData{
				Name: c.Name, Type: c.Type, Topic: c.Topic, ParentID: c.ParentID,
			})
		})
	})

	s.AddHandler(func(s *discordgo.Session, r *discordgo.GuildRoleDelete) {
		executor := fetchLatestAuditExecutor(s, r.GuildID, discordgo.AuditLogActionRoleDelete)
		b.Sec.TrackNukeAction(s, r.GuildID, executor, "ROLE_DELETE", nil)
	})

	s.AddHandler(func(s *discordgo.Session, ban *discordgo.GuildBanAdd) {
		g := b.Store.GetGuild(ban.GuildID)
		if g.BanLogChannel != "" {
			_, _ = ui.SendV2ChannelMessage(s.Token, g.BanLogChannel, ui.BuildStatusCardV2(ui.E("dw_block")+" Member Banned", fmt.Sprintf("**User:** %s (`%s`)", ban.User.Username, ban.User.ID), ui.ColorAlertRed))
		}
		executor := fetchLatestAuditExecutor(s, ban.GuildID, discordgo.AuditLogActionMemberBanAdd)
		b.Sec.TrackNukeAction(s, ban.GuildID, executor, "MASS_BAN_ATTEMPT", func() {
			_ = s.GuildBanDelete(ban.GuildID, ban.User.ID)
		})
	})

	s.AddHandler(func(s *discordgo.Session, wh *discordgo.WebhooksUpdate) {
		g := b.Store.GetGuild(wh.GuildID)
		if !g.SecWebhookProtection {
			return
		}
		executor := fetchLatestAuditExecutor(s, wh.GuildID, discordgo.AuditLogActionWebhookCreate)
		if hooks, err := s.ChannelWebhooks(wh.ChannelID); err == nil {
			for _, h := range hooks {
				allowed := false
				for _, id := range g.AllowedWebhooks {
					if id == h.ID {
						allowed = true
						break
					}
				}
				if !allowed && (h.User == nil || h.User.ID != s.State.User.ID) {
					_ = s.WebhookDelete(h.ID)
					if executor != "" && executor != b.Cfg.BotOwnerID {
						until := time.Now().Add(time.Duration(g.WebhookTimeoutMin) * time.Minute)
						_ = s.GuildMemberTimeout(wh.GuildID, executor, &until)
					}
				}
			}
		}
		b.Sec.TrackNukeAction(s, wh.GuildID, executor, "WEBHOOK_CREATE", nil)
	})
}

func fetchLatestAuditExecutor(s *discordgo.Session, guildID string, actionType discordgo.AuditLogAction) string {
	logs, err := s.GuildAuditLog(guildID, "", "", int(actionType), 1)
	if err != nil || len(logs.AuditLogEntries) == 0 {
		return ""
	}
	return logs.AuditLogEntries[0].UserID
}

func (b *DarkwallBot) startChannelStatusUpdater() {
	for {
		time.Sleep(60 * time.Second)
		for _, guild := range b.Session.State.Guilds {
			gc := b.Store.GetGuild(guild.ID)
			if gc.ChannelStatusChannel == "" || gc.ChannelStatusMsgID == "" {
				continue
			}
			_, planTier := b.Store.IsGuildLicensed(guild.ID, guild.OwnerID, b.Cfg.BotOwnerID)
			board := commands.BuildGuildStatusBoard(b.Session, gc, planTier)
			_ = ui.EditV2ChannelMessage(b.Session.Token, gc.ChannelStatusChannel, gc.ChannelStatusMsgID, board)
		}
	}
}
