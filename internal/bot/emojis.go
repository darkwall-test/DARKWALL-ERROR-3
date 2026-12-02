package bot

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"darkwall-security-bot/internal/ui"
)

type appEmojiList struct {
	Items []struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Animated bool   `json:"animated"`
	} `json:"items"`
}

func (b *DarkwallBot) SyncApplicationEmojis() {
	appID := b.Session.State.User.ID
	apiURL := fmt.Sprintf("https://discord.com/api/v10/applications/%s/emojis", appID)

	req, _ := http.NewRequest("GET", apiURL, nil)
	req.Header.Set("Authorization", "Bot "+b.Cfg.DiscordToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("[EMOJI SYNC ERROR] %v", err)
		return
	}
	defer resp.Body.Close()

	existing := make(map[string]string)
	if resp.StatusCode == 200 {
		var list appEmojiList
		if err := json.NewDecoder(resp.Body).Decode(&list); err == nil {
			for _, item := range list.Items {
				prefix := ":"
				if item.Animated {
					prefix = "a:"
				}
				formatted := fmt.Sprintf("<%s%s:%s>", prefix, item.Name, item.ID)
				existing[item.Name] = formatted
				ui.SetEmoji(item.Name, formatted)
			}
		}
	}

	entries, err := os.ReadDir("assets/emojis")
	if err != nil {
		return
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".gif" && ext != ".png" {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ext)
		if formatted, exists := existing[name]; exists {
			ui.SetEmoji(name, formatted)
			continue
		}

		data, err := os.ReadFile(filepath.Join("assets/emojis", entry.Name()))
		if err != nil {
			continue
		}
		mime := "image/png"
		if ext == ".gif" {
			mime = "image/gif"
		}
		dataURI := fmt.Sprintf("data:%s;base64,%s", mime, base64.StdEncoding.EncodeToString(data))
		payload, _ := json.Marshal(map[string]string{"name": name, "image": dataURI})

		upReq, _ := http.NewRequest("POST", apiURL, bytes.NewReader(payload))
		upReq.Header.Set("Authorization", "Bot "+b.Cfg.DiscordToken)
		upReq.Header.Set("Content-Type", "application/json")
		upResp, err := http.DefaultClient.Do(upReq)
		if err != nil {
			continue
		}
		bodyBytes, _ := io.ReadAll(upResp.Body)
		upResp.Body.Close()

		if upResp.StatusCode == 201 || upResp.StatusCode == 200 {
			var created struct {
				ID       string `json:"id"`
				Name     string `json:"name"`
				Animated bool   `json:"animated"`
			}
			if json.Unmarshal(bodyBytes, &created) == nil && created.ID != "" {
				prefix := ":"
				if created.Animated {
					prefix = "a:"
				}
				formatted := fmt.Sprintf("<%s%s:%s>", prefix, created.Name, created.ID)
				ui.SetEmoji(created.Name, formatted)
				log.Printf("[EMOJI SYNC] Uploaded %s -> %s", entry.Name(), formatted)
			}
		}
	}
}
