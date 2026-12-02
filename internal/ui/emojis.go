package ui

import (
	"strings"
	"sync"
)

var (
	emojiMu  sync.RWMutex
	emojiMap = map[string]string{
		"dw_shield":   "▪",
		"dw_ai":       "▪",
		"dw_database": "▪",
		"dw_block":    "▪",
		"dw_bot":      "▪",
		"dw_logs":     "▪",
		"dw_settings": "▪",
		"dw_clock":    "▪",
		"dw_dot":      "▪",
		"dw_off":      "▪",
		"dw_link":     "▪",
		"dw_crown":    "▪",
	}
)

func SetEmoji(name, formatted string) {
	emojiMu.Lock()
	defer emojiMu.Unlock()
	emojiMap[name] = formatted
}

func E(name string) string {
	emojiMu.RLock()
	defer emojiMu.RUnlock()
	if val, ok := emojiMap[name]; ok {
		return val
	}
	return "▪"
}

type V2Emoji struct {
	Name     string `json:"name,omitempty"`
	ID       string `json:"id,omitempty"`
	Animated bool   `json:"animated,omitempty"`
}

// V2Icon returns nil if the custom application emoji is not synced yet so Discord never rejects invalid emoji strings.
func V2Icon(name string) *V2Emoji {
	raw := E(name)
	if !strings.HasPrefix(raw, "<") || !strings.HasSuffix(raw, ">") {
		return nil
	}
	inner := strings.TrimSuffix(strings.TrimPrefix(raw, "<"), ">")
	parts := strings.Split(inner, ":")
	if len(parts) != 3 || parts[2] == "" {
		return nil
	}
	return &V2Emoji{
		Name:     parts[1],
		ID:       parts[2],
		Animated: parts[0] == "a",
	}
}
