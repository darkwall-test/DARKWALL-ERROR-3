package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"darkwall-security-bot/internal/bot"
	"darkwall-security-bot/internal/config"
	"darkwall-security-bot/internal/database"
)

func main() {
	cfg := config.Load()
	store := database.NewStore(cfg.DatabaseURL)
	// Environment values are useful defaults when the optional database is
	// unavailable or the global-config row has not yet been customized.
	if store.Global.SupportInvite == "" {
		store.Global.SupportInvite = cfg.SupportServerInvite
	}
	if store.Global.BotInvite == "" {
		store.Global.BotInvite = cfg.BotInviteURL
	}

	dwBot, err := bot.New(cfg, store)
	if err != nil {
		log.Fatalf("[DARKWALL] Failed initializing bot: %v", err)
	}

	if err := dwBot.Start(); err != nil {
		log.Fatalf("[DARKWALL] Failed connecting to Discord Gateway: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "DARKWALL • SECURITY PRO V2 | Status: ONLINE | Developer: Error")
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, `{"status":"ok","bot":"DARKWALL","developer":"Error","uptime":"%s"}`, time.Now().Format(time.RFC3339))
	})

	go func() {
		log.Printf("[RENDER HTTP] Health server listening on :%s", cfg.Port)
		if err := http.ListenAndServe(":"+cfg.Port, mux); err != nil {
			log.Fatalf("[RENDER HTTP] Server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-stop

	log.Println("[DARKWALL] Shutting down gracefully...")
	_ = dwBot.Session.Close()
}
