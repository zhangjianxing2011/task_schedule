package handler

import (
	"errors"
	"net/http"
	"strconv"

	"task-schedule-server/internal/common"
	"task-schedule-server/internal/middleware"
	"task-schedule-server/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type NotificationHandler struct {
	notifyService *service.NotificationService
}

func NewNotificationHandler(notifyService *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{notifyService: notifyService}
}

func (h *NotificationHandler) TestTelegram(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未授权")
		return
	}

	if err := h.notifyService.SendTest(userID); err != nil {
		common.Fail(c, common.ErrCodeInternal, "发送测试消息失败: "+err.Error())
		return
	}

	common.SuccessWithMessage(c, nil, "测试消息发送成功，请查收 Telegram 消息")
}

func (h *NotificationHandler) GetLogs(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未授权")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	status := c.Query("status")
	nType := c.Query("type")
	startTime := c.Query("startTime")
	endTime := c.Query("endTime")
	keyword := c.Query("keyword")

	res, err := h.notifyService.ListLogs(userID, page, pageSize, status, nType, startTime, endTime, keyword)
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, "获取日志失败: "+err.Error())
		return
	}

	common.Success(c, res)
}

func (h *NotificationHandler) DeleteLog(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.FailWithStatus(c, http.StatusUnauthorized, common.ErrCodeUnauthorized, "未授权")
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 63)
	if err != nil || id == 0 {
		common.FailWithStatus(c, http.StatusBadRequest, common.ErrCodeParam, "无效的推送记录 ID")
		return
	}
	err = h.notifyService.DeleteLog(userID, uint(id))
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		common.FailWithStatus(c, http.StatusNotFound, common.ErrCodeNotFound, "推送记录不存在或已删除")
	case err != nil:
		common.FailWithStatus(c, http.StatusInternalServerError, common.ErrCodeInternal, "删除推送记录失败")
	default:
		common.SuccessWithMessage(c, nil, "推送记录已删除")
	}
}

func (h *NotificationHandler) GetDashboardStats(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未授权")
		return
	}

	stats, err := h.notifyService.GetDashboardStats(userID)
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, "获取统计失败: "+err.Error())
		return
	}

	common.Success(c, stats)
}
