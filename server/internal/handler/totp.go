package handler

import (
	"strconv"

	"task-schedule-server/internal/common"
	"task-schedule-server/internal/middleware"
	"task-schedule-server/internal/service"

	"github.com/gin-gonic/gin"
)

type TotpHandler struct {
	totpService *service.TotpService
}

func NewTotpHandler(totpService *service.TotpService) *TotpHandler {
	return &TotpHandler{totpService: totpService}
}

// List returns all TOTP accounts with live codes
func (h *TotpHandler) List(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未授权")
		return
	}

	accounts, err := h.totpService.List(userID)
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, "查询失败: "+err.Error())
		return
	}

	common.Success(c, accounts)
}

// Create manually creates or parses an otpauth:// URI
func (h *TotpHandler) Create(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未授权")
		return
	}

	var req service.CreateTotpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.ErrCodeParam, "参数验证失败: "+err.Error())
		return
	}

	item, err := h.totpService.Create(userID, &req)
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, err.Error())
		return
	}

	common.SuccessWithMessage(c, item, "添加成功")
}

// Update updates an existing TOTP account
func (h *TotpHandler) Update(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未授权")
		return
	}

	idParam, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		common.Fail(c, common.ErrCodeParam, "无效的 ID")
		return
	}

	var req service.UpdateTotpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.ErrCodeParam, "参数验证失败: "+err.Error())
		return
	}

	item, err := h.totpService.Update(userID, uint(idParam), &req)
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, err.Error())
		return
	}

	common.SuccessWithMessage(c, item, "修改成功")
}

// ImportGoogleAuth imports from Google Authenticator migration payload
func (h *TotpHandler) ImportGoogleAuth(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未授权")
		return
	}

	var req service.ImportGoogleAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.ErrCodeParam, "参数验证失败: "+err.Error())
		return
	}

	accounts, err := h.totpService.ImportGoogleAuth(userID, req.MigrationURI)
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, "导入失败: "+err.Error())
		return
	}

	common.SuccessWithMessage(c, accounts, "导入成功")
}

type ToggleShareRequest struct {
	Enabled bool `json:"enabled"`
}

func (h *TotpHandler) ToggleShare(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未授权")
		return
	}

	idParam, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		common.Fail(c, common.ErrCodeParam, "无效的 ID")
		return
	}

	var req ToggleShareRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.ErrCodeParam, "参数验证失败: "+err.Error())
		return
	}

	item, err := h.totpService.ToggleShare(userID, uint(idParam), req.Enabled)
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, err.Error())
		return
	}

	common.SuccessWithMessage(c, item, "设置成功")
}

func (h *TotpHandler) RegenerateShareToken(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未授权")
		return
	}

	idParam, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		common.Fail(c, common.ErrCodeParam, "无效的 ID")
		return
	}

	newToken, err := h.totpService.RegenerateShareToken(userID, uint(idParam))
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, err.Error())
		return
	}

	common.SuccessWithMessage(c, gin.H{"shareToken": newToken}, "链接已重置")
}

func (h *TotpHandler) Delete(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未授权")
		return
	}

	idParam, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		common.Fail(c, common.ErrCodeParam, "无效的 ID")
		return
	}

	if err := h.totpService.Delete(userID, uint(idParam)); err != nil {
		common.Fail(c, common.ErrCodeInternal, err.Error())
		return
	}

	common.SuccessWithMessage(c, nil, "删除成功")
}

// GetPublicCode is public (unauthenticated) - accessed via shareToken
func (h *TotpHandler) GetPublicCode(c *gin.Context) {
	shareToken := c.Param("shareToken")
	if shareToken == "" {
		common.Fail(c, common.ErrCodeParam, "无效的分享令牌")
		return
	}

	resp, err := h.totpService.GetPublicCode(shareToken)
	if err != nil {
		common.Fail(c, common.ErrCodeNotFound, err.Error())
		return
	}

	common.Success(c, resp)
}
