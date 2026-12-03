# DARKWALL Security Bot — TypeScript edition

TypeScript + discord.js v14. Includes server-owner welcome DM, bot-owner join alert, slash commands, health endpoint, configurable category status, bot presence status, and opt-in anti-nuke audit-log alerts.

## Render
1. Create a new Render Web Service from this repository and use the included Dockerfile/render.yaml.
2. Set `DISCORD_TOKEN` and `BOT_OWNER_ID` in Render Environment.
3. Enable Server Members, Message Content, and Server Moderation intents in Discord Developer Portal as needed. Invite with View Audit Log, Send Messages, Embed Links, Manage Channels (for category status), and application-command permissions. Keep bot role below the owner and above only the channels/roles it needs.
4. Ensure the bot's role has View Audit Log to identify audit-log actors. Slash commands register globally on startup; allow some time for propagation.

## Commands
- `/help`
- `/security mode:on|off` — opt-in audit-log alert monitoring; no automatic bans/kicks.
- `/security_status`
- `/setup log_channel:<channel>`
- `/setcategory-status category_id:<id> text:<text>` — renames the category to the supplied text.
- `/status text:<text>` — server owner or bot owner only.
- `/dashboard` and `/support` — Coming Soon.

## Notes
Guild settings currently live in memory and reset on process restart. For durable settings, connect a persistent database before production use. Anti-nuke alerts are best-effort and require Discord audit-log access; this implementation does not claim complete prevention or automatic recovery. Test on a private server first. Do not commit your bot token.
