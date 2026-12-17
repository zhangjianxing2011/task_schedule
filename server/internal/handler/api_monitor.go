package handler

import (
	"errors"
	"strconv"

	"task-schedule-server/internal/common"
	"task-schedule-server/internal/middleware"
	"task-schedule-server/internal/service"

	"github.com/gin-gonic/gin"
)

type ApiMonitorHandler struct {
	apiService *service.ApiMonitorService
}

func NewApiMonitorHandler(apiService *service.ApiMonitorService) *ApiMonitorHandler {
	return &ApiMonitorHandler{
		apiService: apiService,
	}
}

func (h *ApiMonitorHandler) List(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未获取到用户身份")
		return
	}

	keyword := c.Query("keyword")
	status := c.Query("status")
	startTime := c.Query("startTime")
	endTime := c.Query("endTime")
	timeField := c.DefaultQuery("timeField", "lastCheckAt")

	list, err := h.apiService.List(userID, keyword, status, startTime, endTime, timeField)
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, "获取接口监控列表失败: "+err.Error())
		return
	}

	common.Success(c, list)
}

func (h *ApiMonitorHandler) Get(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未获取到用户身份")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		common.Fail(c, common.ErrCodeParam, "参数ID格式错误")
		return
	}

	monitor, err := h.apiService.Get(userID, uint(id))
	if err != nil {
		common.Fail(c, common.ErrCodeNotFound, err.Error())
		return
	}

	common.Success(c, monitor)
}

func (h *ApiMonitorHandler) Create(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未获取到用户身份")
		return
	}

	var req service.CreateApiMonitorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.ErrCodeParam, "参数验证失败: "+err.Error())
		return
	}

	monitor, err := h.apiService.Create(userID, &req)
	if err != nil {
		if errors.Is(err, service.ErrMonitorURL) {
			common.Fail(c, common.ErrCodeParam, err.Error())
			return
		}
		common.Fail(c, common.ErrCodeInternal, "创建接口监控失败: "+err.Error())
		return
	}

	common.SuccessWithMessage(c, monitor, "接口监控创建成功")
}

func (h *ApiMonitorHandler) Update(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未获取到用户身份")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		common.Fail(c, common.ErrCodeParam, "参数ID格式错误")
		return
	}

	var req service.UpdateApiMonitorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.ErrCodeParam, "参数验证失败: "+err.Error())
		return
	}

	monitor, err := h.apiService.Update(userID, uint(id), &req)
	if err != nil {
		if errors.Is(err, service.ErrMonitorURL) {
			common.Fail(c, common.ErrCodeParam, err.Error())
			return
		}
		common.Fail(c, common.ErrCodeInternal, "更新接口监控失败: "+err.Error())
		return
	}

	common.SuccessWithMessage(c, monitor, "接口监控更新成功")
}

func (h *ApiMonitorHandler) Delete(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未获取到用户身份")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		common.Fail(c, common.ErrCodeParam, "参数ID格式错误")
		return
	}

	if err := h.apiService.Delete(userID, uint(id)); err != nil {
		common.Fail(c, common.ErrCodeInternal, "删除失败: "+err.Error())
		return
	}

	common.SuccessWithMessage(c, nil, "删除成功")
}

func (h *ApiMonitorHandler) Check(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未获取到用户身份")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		common.Fail(c, common.ErrCodeParam, "参数ID格式错误")
		return
	}

	result, err := h.apiService.Check(userID, uint(id))
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, "检测失败: "+err.Error())
		return
	}

	common.SuccessWithMessage(c, result, "检测完成")
}

func (h *ApiMonitorHandler) TestDirect(c *gin.Context) {
	var req service.CreateApiMonitorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.ErrCodeParam, "参数验证失败: "+err.Error())
		return
	}

	result, err := h.apiService.TestDirect(&req)
	if err != nil {
		common.Fail(c, common.ErrCodeParam, err.Error())
		return
	}
	common.Success(c, result)
}
