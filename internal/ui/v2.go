package ui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

const (
	ColorObsidian = 0x0D0E12
	ColorGraphite = 0x2B2D31
	ColorAlertRed = 0xEF4444
	ColorEmerald  = 0x248046

	FlagEphemeral      = 1 << 6
	FlagIsComponentsV2 = 1 << 15

	CompActionRow     = 1
	CompButton        = 2
	CompStringSelect  = 3
	CompUserSelect    = 5
	CompRoleSelect    = 6
	CompChannelSelect = 8
	CompSection       = 9
	CompTextDisplay   = 10
	CompSeparator     = 14
	CompContainer     = 17

	BtnPrimary   = 1
	BtnSecondary = 2
	BtnSuccess   = 3
	BtnDanger    = 4
	BtnLink      = 5
)

type V2Payload struct {
	Flags      int           `json:"flags"`
	Components []interface{} `json:"components"`
}

func Container(accent int, items ...interface{}) map[string]interface{} {
	if accent == 0 {
		accent = ColorGraphite
	}
	return map[string]interface{}{
		"type":         CompContainer,
		"accent_color": accent,
		"components":   items,
	}
}

func Text(content string) map[string]interface{} {
	return map[string]interface{}{
		"type":    CompTextDisplay,
		"content": content,
	}
}

func Sep(divider bool) map[string]interface{} {
	return map[string]interface{}{
		"type":    CompSeparator,
		"divider": divider,
		"spacing": 1,
	}
}

func Section(textLines string, accessory map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"type": CompSection,
		"components": []interface{}{
			Text(textLines),
		},
		"accessory": accessory,
	}
}

func GearBtn(customID string, active bool) map[string]interface{} {
	style := BtnSecondary
	if active {
		style = BtnSuccess
	}
	b := map[string]interface{}{
		"type":      CompButton,
		"style":     style,
		"custom_id": customID,
	}
	if ico := V2Icon("dw_settings"); ico != nil {
		b["emoji"] = ico
	} else {
		b["label"] = "Configure"
	}
	return b
}

func Btn(label, customID string, style int, iconName string) map[string]interface{} {
	b := map[string]interface{}{
		"type":      CompButton,
		"style":     style,
		"custom_id": customID,
	}
	if ico := V2Icon(iconName); iconName != "" && ico != nil {
		b["emoji"] = ico
	}
	if label != "" {
		b["label"] = label
	} else if _, hasEmoji := b["emoji"]; !hasEmoji {
		b["label"] = "Open"
	}
	return b
}

func LinkBtn(label, url, iconName string) map[string]interface{} {
	b := map[string]interface{}{
		"type":  CompButton,
		"style": BtnLink,
		"label": label,
		"url":   url,
	}
	if ico := V2Icon(iconName); iconName != "" && ico != nil {
		b["emoji"] = ico
	}
	return b
}

func DashboardBtn(dashURL string) map[string]interface{} {
	if strings.TrimSpace(dashURL) != "" {
		return LinkBtn("Web Dashboard", strings.TrimSpace(dashURL), "dw_crown")
	}
	return Btn("Dashboard • Coming Soon", "dashboard_coming_soon", BtnSecondary, "dw_crown")
}

func Row(components ...interface{}) map[string]interface{} {
	return map[string]interface{}{
		"type":       CompActionRow,
		"components": components,
	}
}

func StringSelect(customID, placeholder string, options []map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"type":        CompStringSelect,
		"custom_id":   customID,
		"placeholder": placeholder,
		"options":     options,
	}
}

func SelectOpt(label, desc, value, iconName string, isDefault bool) map[string]interface{} {
	opt := map[string]interface{}{
		"label":   label,
		"value":   value,
		"default": isDefault,
	}
	if desc != "" {
		opt["description"] = desc
	}
	if ico := V2Icon(iconName); iconName != "" && ico != nil {
		opt["emoji"] = ico
	}
	return opt
}

func ChannelSelect(customID, placeholder string, channelTypes []int) map[string]interface{} {
	sel := map[string]interface{}{
		"type":        CompChannelSelect,
		"custom_id":   customID,
		"placeholder": placeholder,
	}
	if len(channelTypes) > 0 {
		sel["channel_types"] = channelTypes
	}
	return sel
}

func RoleSelect(customID, placeholder string) map[string]interface{} {
	return map[string]interface{}{
		"type":        CompRoleSelect,
		"custom_id":   customID,
		"placeholder": placeholder,
	}
}

func UserSelect(customID, placeholder string) map[string]interface{} {
	return map[string]interface{}{
		"type":        CompUserSelect,
		"custom_id":   customID,
		"placeholder": placeholder,
	}
}

func formatAuthToken(token string) string {
	token = strings.TrimSpace(token)
	if strings.HasPrefix(token, "Bot ") {
		return token
	}
	return "Bot " + token
}

func SendV2Interaction(interactionID, interactionToken string, respType int, ephemeral bool, components []interface{}) error {
	flags := FlagIsComponentsV2
	if ephemeral {
		flags |= FlagEphemeral
	}
	body, _ := json.Marshal(map[string]interface{}{
		"type": respType,
		"data": V2Payload{
			Flags:      flags,
			Components: components,
		},
	})
	url := fmt.Sprintf("https://discord.com/api/v10/interactions/%s/%s/callback", interactionID, interactionToken)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("[V2 INTERACTION HTTP ERROR] %v", err)
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		log.Printf("[V2 INTERACTION API ERROR %d] %s", resp.StatusCode, string(b))
		return fmt.Errorf("discord v2 callback %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

func DeleteInteractionResponse(appID, interactionToken string) error {
	url := fmt.Sprintf("https://discord.com/api/v10/webhooks/%s/%s/messages/@original", appID, interactionToken)
	req, _ := http.NewRequest("DELETE", url, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func SendV2ChannelMessage(botToken, channelID string, components []interface{}) (string, error) {
	body, _ := json.Marshal(V2Payload{
		Flags:      FlagIsComponentsV2,
		Components: components,
	})
	url := fmt.Sprintf("https://discord.com/api/v10/channels/%s/messages", channelID)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
	req.Header.Set("Authorization", formatAuthToken(botToken))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("[V2 MSG HTTP ERROR] %v", err)
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		log.Printf("[V2 MSG API ERROR %d] %s", resp.StatusCode, string(b))
		return "", fmt.Errorf("discord v2 channel msg %d: %s", resp.StatusCode, string(b))
	}
	var out struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(b, &out)
	return out.ID, nil
}

func SendV2InteractionModal(interactionID, interactionToken, customID, title string, components interface{}) error {
	body, _ := json.Marshal(map[string]interface{}{
		"type": 9,
		"data": map[string]interface{}{
			"custom_id":  customID,
			"title":      title,
			"components": components,
		},
	})
	url := fmt.Sprintf("https://discord.com/api/v10/interactions/%s/%s/callback", interactionID, interactionToken)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("[MODAL HTTP ERROR] %v", err)
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		log.Printf("[MODAL API ERROR %d] %s", resp.StatusCode, string(b))
		return fmt.Errorf("modal callback %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

func EditV2ChannelMessage(botToken, channelID, messageID string, components []interface{}) error {
	body, _ := json.Marshal(V2Payload{
		Flags:      FlagIsComponentsV2,
		Components: components,
	})
	url := fmt.Sprintf("https://discord.com/api/v10/channels/%s/messages/%s", channelID, messageID)
	req, _ := http.NewRequest("PATCH", url, bytes.NewReader(body))
	req.Header.Set("Authorization", formatAuthToken(botToken))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("discord v2 edit msg %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

func SendDeferredInteraction(interactionID, interactionToken string, respType int, ephemeral bool) error {
	flags := FlagIsComponentsV2
	if ephemeral {
		flags |= FlagEphemeral
	}
	body, _ := json.Marshal(map[string]interface{}{
		"type": respType,
		"data": map[string]interface{}{
			"flags": flags,
		},
	})
	url := fmt.Sprintf("https://discord.com/api/v10/interactions/%s/%s/callback", interactionID, interactionToken)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("[DEFER INTERACTION HTTP ERROR] %v", err)
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		log.Printf("[DEFER INTERACTION API ERROR %d] %s", resp.StatusCode, string(b))
		return fmt.Errorf("discord defer callback %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

func EditInteractionResponse(appID, interactionToken string, components []interface{}) error {
	body, _ := json.Marshal(V2Payload{
		Flags:      FlagIsComponentsV2,
		Components: components,
	})
	url := fmt.Sprintf("https://discord.com/api/v10/webhooks/%s/%s/messages/@original", appID, interactionToken)
	req, _ := http.NewRequest("PATCH", url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("[EDIT INTERACTION HTTP ERROR] %v", err)
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		log.Printf("[EDIT INTERACTION API ERROR %d] %s", resp.StatusCode, string(b))
		return fmt.Errorf("discord edit response %d: %s", resp.StatusCode, string(b))
	}
	return nil
}
