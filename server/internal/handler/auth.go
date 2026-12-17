package handler

import (
	"errors"
	"net/http"

	"task-schedule-server/internal/common"
	"task-schedule-server/internal/middleware"
	"task-schedule-server/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	common.FailWithStatus(c, http.StatusForbidden, common.ErrCodeForbidden, "已关闭注册")
}

func loginLimited(c *gin.Context, limit *service.LoginLimit) {
	c.Header("Retry-After", limit.Seconds)
	common.FailWithStatus(c, http.StatusTooManyRequests, common.ErrCodeRateLimit, limit.Error())
}

func (h *AuthHandler) Login(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if limit := h.authService.LimitLogin(c.ClientIP()); limit != nil {
		loginLimited(c, limit)
		return
	}
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.ErrCodeParam, "参数验证失败: "+err.Error())
		return
	}

	token, user, err := h.authService.Login(&req)
	if err != nil {
		var limit *service.LoginLimit
		switch {
		case errors.As(err, &limit):
			loginLimited(c, limit)
		case errors.Is(err, service.ErrCredentials):
			common.FailWithStatus(c, http.StatusUnauthorized, common.ErrCodeUnauthorized, err.Error())
		default:
			common.FailWithStatus(c, http.StatusServiceUnavailable, common.ErrCodeInternal, "登录服务暂时不可用")
		}
		return
	}

	common.SuccessWithMessage(c, gin.H{
		"token": token,
		"user": gin.H{
			"id":                  user.ID,
			"username":            user.Username,
			"telegramBotToken":    user.TelegramBotToken,
			"telegramChatId":      user.TelegramChatID,
			"defaultReminderDays": user.DefaultReminderDays,
		},
	}, "登录成功")
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未获取到用户身份")
		return
	}

	profile, err := h.authService.GetProfile(userID)
	if err != nil {
		common.Fail(c, common.ErrCodeNotFound, "用户不存在")
		return
	}

	common.Success(c, profile)
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未获取到用户身份")
		return
	}

	var req service.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.ErrCodeParam, "参数验证失败: "+err.Error())
		return
	}

	profile, err := h.authService.UpdateProfile(userID, &req)
	if err != nil {
		common.Fail(c, common.ErrCodeParam, "更新失败: "+err.Error())
		return
	}

	common.SuccessWithMessage(c, profile, "修改成功")
}
