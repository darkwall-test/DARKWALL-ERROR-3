package security

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

func CheckAIModeration(apiKey, message string) bool {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" || len(message) < 2 {
		return false
	}

	client := &http.Client{Timeout: 4 * time.Second}
	prompt := "You are a strict Discord chat safety classifier. Determine if the following message contains profanity, slurs, harassment, or disguised/obfuscated bad words (e.g., f*ck, @ss, b1tch, Tamil/Tanglish abuse). Reply with ONLY 'UNSAFE' or 'SAFE'. Message: " + message

	if strings.HasPrefix(apiKey, "AIza") {
		url := "https://generativelanguage.googleapis.com/v1beta/models/gemini-2.5-flash:generateContent?key=" + apiKey
		body, _ := json.Marshal(map[string]interface{}{
			"contents": []map[string]interface{}{
				{"parts": []map[string]string{{"text": prompt}}},
			},
		})
		req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		var out struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}
		if json.NewDecoder(resp.Body).Decode(&out) == nil && len(out.Candidates) > 0 && len(out.Candidates[0].Content.Parts) > 0 {
			ans := strings.ToUpper(strings.TrimSpace(out.Candidates[0].Content.Parts[0].Text))
			return strings.Contains(ans, "UNSAFE")
		}
		return false
	}

	url := "https://api.groq.com/openai/v1/chat/completions"
	model := "llama-3.1-8b-instant"
	if !strings.HasPrefix(apiKey, "gsk_") {
		url = "https://api.openai.com/v1/chat/completions"
		model = "gpt-4o-mini"
	}

	body, _ := json.Marshal(map[string]interface{}{
		"model":       model,
		"temperature": 0,
		"max_tokens":  5,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	})
	req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if json.NewDecoder(resp.Body).Decode(&out) == nil && len(out.Choices) > 0 {
		ans := strings.ToUpper(strings.TrimSpace(out.Choices[0].Message.Content))
		return strings.Contains(ans, "UNSAFE")
	}
	return false
}
