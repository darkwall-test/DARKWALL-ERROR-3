# DARKWALL • Security Bot

Go-based Discord security bot. The project keeps its existing command, security, database, and UI modules.

## Required environment variables

- `DISCORD_TOKEN` — Discord bot token.
- `BOT_OWNER_ID` — Discord user ID that receives private new-server alerts.
- `DATABASE_URL` — PostgreSQL connection string. The database is optional for a local smoke run, but persistent configuration, licenses, and announcement history require it.
- `PORT` — HTTP health server port (Render supplies this automatically).

Optional variables: `BOT_INVITE_URL`, `SUPPORT_SERVER_INVITE`, `AI_API_KEY`, `PAYMENT_UPI_ID`, `PAYMENT_PAYPAL`, `PLAN_BASIC_PRICE`, and `PLAN_AI_PRICE`.

## Discord setup

Enable the **Server Members Intent** and **Message Content Intent** in the Discord Developer Portal. Invite the bot with the permissions required by the features you enable. Place its role above the roles it must manage; Discord role hierarchy still applies.

## Database setup

Run `schema.sql` against your PostgreSQL database before deployment. Keep `DATABASE_URL` private. Without PostgreSQL, the bot can start, but configuration and announcement history are not persistent.

## Run locally

```sh
cp .env.example .env
# Fill in DISCORD_TOKEN and BOT_OWNER_ID (and DATABASE_URL if using PostgreSQL)
go mod download
go run ./cmd/bot
```

## Render deployment

Connect the repository to Render and use the included `render.yaml`. Set all required environment variables in the Render dashboard. Apply `schema.sql` to the PostgreSQL database and set its connection string as `DATABASE_URL`.

Health endpoints: `/` and `/health`.

## New-server notifications

When the bot joins a server for the first time (per saved announcement history), it attempts to DM:

1. The server owner with a welcome and role-position setup instructions.
2. The configured bot owner with a private server-join notice.

Discord may prevent DMs when a recipient has disabled server-member DMs or blocked the bot. The bot logs DM delivery failures; it cannot override Discord privacy settings.

## Verification note

Run `go test ./...` and deploy to a test Discord server before production use. Discord permissions, gateway intents, database connectivity, and live event behavior must be verified in the target environment.
