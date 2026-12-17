package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type TelegramService struct {
	client *http.Client
}

func NewTelegramService() *TelegramService {
	return &TelegramService{
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

type telegramSendMessagePayload struct {
	ChatID      string      `json:"chat_id"`
	Text        string      `json:"text"`
	ParseMode   string      `json:"parse_mode,omitempty"`
	ReplyMarkup interface{} `json:"reply_markup,omitempty"`
}

func (s *TelegramService) SendMessage(botToken, chatID, message string) error {
	return s.SendMessageWithKeyboard(botToken, chatID, message, nil)
}

func (s *TelegramService) SendMessageWithKeyboard(botToken, chatID, message string, keyboard interface{}) error {
	return s.send(botToken, chatID, message, "Markdown", keyboard)
}

func (s *TelegramService) send(botToken, chatID, message, parseMode string, keyboard interface{}) error {
	if botToken == "" || chatID == "" {
		return fmt.Errorf("Telegram Bot Token 或 Chat ID 未配置")
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)

	payload := telegramSendMessagePayload{
		ChatID:      chatID,
		Text:        message,
		ParseMode:   parseMode,
		ReplyMarkup: keyboard,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("序列化消息失败: %w", err)
	}

	resp, err := s.client.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("请求 Telegram API 失败: %s", strings.ReplaceAll(err.Error(), botToken, "[redacted]"))
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Telegram 返回错误 (%d): %s", resp.StatusCode, string(respBody))
	}

	return nil
}

type telegramSetWebhookPayload struct {
	URL                string `json:"url"`
	SecretToken        string `json:"secret_token,omitempty"`
	DropPendingUpdates bool   `json:"drop_pending_updates"`
}

func (s *TelegramService) SetWebhook(botToken, webhookURL, secretToken string) error {
	if botToken == "" {
		return fmt.Errorf("Telegram Bot Token 不能为空")
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/setWebhook", botToken)
	payload := telegramSetWebhookPayload{
		URL:                webhookURL,
		SecretToken:        secretToken,
		DropPendingUpdates: false,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("序列化 Webhook 参数失败: %w", err)
	}

	resp, err := s.client.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("请求 Telegram setWebhook 失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Telegram 返回错误 (%d): %s", resp.StatusCode, string(respBody))
	}

	var tgResp struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(respBody, &tgResp); err == nil && !tgResp.OK {
		return fmt.Errorf("设置 Webhook 失败: %s", tgResp.Description)
	}

	return nil
}

func (s *TelegramService) GetWebhookInfo(botToken string) (map[string]interface{}, error) {
	if botToken == "" {
		return nil, fmt.Errorf("Telegram Bot Token 不能为空")
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/getWebhookInfo", botToken)
	resp, err := s.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, err
	}
	return result, nil
}
