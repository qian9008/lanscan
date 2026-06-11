package telegram

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"lanscan/internal/config"
)

type TelegramBot struct {
	token   string
	chatID  string
	enabled bool
	client  *http.Client
}

type TelegramMessage struct {
	ChatID    string `json:"chat_id"`
	Text      string `json:"text"`
	ParseMode string `json:"parse_mode"`
}

type TelegramResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
}

func NewTelegramBot(cfg *config.Config) *TelegramBot {
	bot := &TelegramBot{
		token:   cfg.TelegramBotToken,
		chatID:  cfg.TelegramChatID,
		enabled: cfg.TelegramEnabled,
		client:  &http.Client{Timeout: 10 * time.Second},
	}

	// 如果配置了代理，使用代理客户端
	if cfg.ProxyEnabled {
		bot.client = createProxyClient(cfg)
	}

	return bot
}

func (t *TelegramBot) SendMessage(message string) error {
	if !t.enabled || t.token == "" || t.chatID == "" {
		return fmt.Errorf("telegram not configured or disabled")
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", t.token)

	msg := TelegramMessage{
		ChatID:    t.chatID,
		Text:      message,
		ParseMode: "HTML",
	}

	jsonData, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal telegram message: %v", err)
	}

	resp, err := t.client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to send telegram message: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read telegram response: %v", err)
	}

	var telegramResp TelegramResponse
	if err := json.Unmarshal(body, &telegramResp); err != nil {
		return fmt.Errorf("failed to unmarshal telegram response: %v", err)
	}

	if !telegramResp.OK {
		return fmt.Errorf("telegram API error: %s", telegramResp.Description)
	}

	return nil
}

func (t *TelegramBot) SendDeviceEvent(eventType, ip, hostname, message string) error {
	if !t.enabled {
		return nil
	}

	emoji := "📱"
	switch eventType {
	case "ONLINE":
		emoji = "🟢"
	case "OFFLINE":
		emoji = "🔴"
	case "NEW_DEVICE":
		emoji = "🆕"
	case "SCAN_START":
		emoji = "🔍"
	case "SCAN_END":
		emoji = "✅"
	}

	formattedMessage := fmt.Sprintf(
		"%s <b>LAN Scanner</b>\n\n"+
			"<b>事件:</b> %s\n"+
			"<b>设备:</b> %s\n"+
			"<b>IP:</b> <code>%s</code>\n\n"+
			"<i>%s</i>\n\n"+
			"时间: %s",
		emoji, eventType, hostname, ip, message, time.Now().Format("2006-01-02 15:04:05"),
	)

	return t.SendMessage(formattedMessage)
}

func createProxyClient(cfg *config.Config) *http.Client {
	if !cfg.ProxyEnabled || cfg.ProxyHost == "" {
		return &http.Client{Timeout: 10 * time.Second}
	}

	proxyURL, err := url.Parse(fmt.Sprintf("socks5://%s:%s", cfg.ProxyHost, fmt.Sprintf("%d", cfg.ProxyPort)))
	if err != nil {
		return &http.Client{Timeout: 10 * time.Second}
	}

	// 如果有用户名密码，添加到URL中
	if cfg.ProxyUsername != "" {
		proxyURL.User = url.UserPassword(cfg.ProxyUsername, cfg.ProxyPassword)
	}

	transport := &http.Transport{
		Proxy: http.ProxyURL(proxyURL),
	}

	return &http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
	}
}
