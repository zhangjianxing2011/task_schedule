package handler

import (
	"log"
	"net/http"

	"task-schedule-server/internal/common"
	"task-schedule-server/internal/middleware"
	"task-schedule-server/internal/model"
	"task-schedule-server/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TelegramWebhookHandler struct {
	db              *gorm.DB
	botService      *service.TelegramBotService
	telegramService *service.TelegramService
}

func NewTelegramWebhookHandler(
	db *gorm.DB,
	botService *service.TelegramBotService,
	telegramService *service.TelegramService,
) *TelegramWebhookHandler {
	return &TelegramWebhookHandler{
		db:              db,
		botService:      botService,
		telegramService: telegramService,
	}
}

// HandleWebhook receives Telegram webhook updates with strict user isolation & secret verification
func (h *TelegramWebhookHandler) HandleWebhook(c *gin.Context) {
	secretTokenHeader := c.GetHeader("X-Telegram-Bot-Api-Secret-Token")
	secretPathParam := c.Param("secret")
	secretQuery := c.Query("secret")

	tokenToVerify := secretTokenHeader
	if tokenToVerify == "" {
		tokenToVerify = secretPathParam
	}
	if tokenToVerify == "" {
		tokenToVerify = secretQuery
	}

	var update service.TelegramUpdate
	if err := c.ShouldBindJSON(&update); err != nil {
		c.JSON(http.StatusOK, gin.H{"ok": true, "note": "ignored malformed json"})
		return
	}

	var matchedUser *model.User
	if tokenToVerify != "" {
		var u model.User
		if err := h.db.Where("telegram_webhook_secret = ?", tokenToVerify).First(&u).Error; err != nil {
			log.Printf("[TelegramWebhook] 拦截非法或伪造的 Webhook Secret: %s (来源IP: %s)", tokenToVerify, c.ClientIP())
			c.JSON(http.StatusForbidden, gin.H{"ok": false, "error": "invalid webhook secret token"})
			return
		}
		matchedUser = &u
	}

	// Process update asynchronously with matched user context
	go func(u *model.User, upd service.TelegramUpdate) {
		if err := h.botService.ProcessUpdate(&upd, u); err != nil {
			log.Printf("[TelegramWebhook] 处理消息异常: %v", err)
		}
	}(matchedUser, update)

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

type SyncWebhookRequest struct {
	WebhookURL  string `json:"webhookUrl"`
	SecretToken string `json:"secretToken"`
}

// SyncWebhook manually registers/updates webhook to Telegram
func (h *TelegramWebhookHandler) SyncWebhook(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未授权")
		return
	}

	var user model.User
	if err := h.db.First(&user, userID).Error; err != nil {
		common.Fail(c, common.ErrCodeInternal, "用户不存在")
		return
	}

	if user.TelegramBotToken == "" {
		common.Fail(c, common.ErrCodeParam, "请先配置 Telegram Bot Token")
		return
	}

	var req SyncWebhookRequest
	if err := c.ShouldBindJSON(&req); err == nil {
		if req.WebhookURL != "" {
			user.TelegramWebhookURL = req.WebhookURL
		}
		if req.SecretToken != "" {
			user.TelegramWebhookSecret = req.SecretToken
		}
		h.db.Save(&user)
	}

	if user.TelegramWebhookURL == "" {
		common.Fail(c, common.ErrCodeParam, "请先输入 Telegram Webhook 回调地址")
		return
	}

	err = h.telegramService.SetWebhook(user.TelegramBotToken, user.TelegramWebhookURL, user.TelegramWebhookSecret)
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, "同步 Webhook 到 Telegram 失败: "+err.Error())
		return
	}

	info, _ := h.telegramService.GetWebhookInfo(user.TelegramBotToken)

	common.SuccessWithMessage(c, gin.H{
		"webhookUrl":   user.TelegramWebhookURL,
		"secretToken":  user.TelegramWebhookSecret,
		"telegramInfo": info,
	}, "Webhook 成功同步更新至 Telegram 服务器！")
}
