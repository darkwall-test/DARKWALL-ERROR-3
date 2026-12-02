package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DiscordToken        string
	BotOwnerID          string
	DatabaseURL         string
	Port                string
	DashboardURL        string
	SupportServerInvite string
	BotInviteURL        string
	ManagedAIKey        string
	PaymentUPI          string
	PaymentPayPal       string
	PlanBasicPrice      string
	PlanAIPrice         string
}

func Load() *Config {
	_ = godotenv.Load()

	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		log.Fatal("[DARKWALL] DISCORD_TOKEN is required")
	}
	ownerID := os.Getenv("BOT_OWNER_ID")
	if ownerID == "" {
		log.Fatal("[DARKWALL] BOT_OWNER_ID is required")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	upi := os.Getenv("PAYMENT_UPI_ID")
	if upi == "" {
		upi = "Contact Developer Error in DM"
	}
	paypal := os.Getenv("PAYMENT_PAYPAL")
	if paypal == "" {
		paypal = "Contact Developer Error in DM"
	}
	basicPrice := os.Getenv("PLAN_BASIC_PRICE")
	if basicPrice == "" {
		basicPrice = "₹199 / $3 per month"
	}
	aiPrice := os.Getenv("PLAN_AI_PRICE")
	if aiPrice == "" {
		aiPrice = "₹349 / $5 per month"
	}

	return &Config{
		DiscordToken:        token,
		BotOwnerID:          ownerID,
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		Port:                port,
		DashboardURL:        os.Getenv("DASHBOARD_URL"),
		SupportServerInvite: os.Getenv("SUPPORT_SERVER_INVITE"),
		BotInviteURL:        os.Getenv("BOT_INVITE_URL"),
		ManagedAIKey:        os.Getenv("AI_API_KEY"),
		PaymentUPI:          upi,
		PaymentPayPal:       paypal,
		PlanBasicPrice:      basicPrice,
		PlanAIPrice:         aiPrice,
	}
}
