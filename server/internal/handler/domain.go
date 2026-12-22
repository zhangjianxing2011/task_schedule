package handler

import (
	"errors"
	"strconv"

	"task-schedule-server/internal/common"
	"task-schedule-server/internal/middleware"
	"task-schedule-server/internal/service"

	"github.com/gin-gonic/gin"
)

type DomainHandler struct {
	domainService *service.DomainService
}

func NewDomainHandler(domainService *service.DomainService) *DomainHandler {
	return &DomainHandler{domainService: domainService}
}

func (h *DomainHandler) List(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未授权")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	search := c.Query("search")
	status := c.Query("status")
	startTime := c.Query("startTime")
	endTime := c.Query("endTime")

	res, err := h.domainService.List(userID, page, pageSize, search, status, startTime, endTime)
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, "查询失败: "+err.Error())
		return
	}

	common.Success(c, res)
}

func (h *DomainHandler) Create(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未授权")
		return
	}

	var req service.CreateDomainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.ErrCodeParam, "参数验证失败: "+err.Error())
		return
	}

	item, err := h.domainService.Create(userID, &req)
	if err != nil {
		if errors.Is(err, service.ErrDomainInvalid) {
			common.Fail(c, common.ErrCodeParam, err.Error())
			return
		}
		common.Fail(c, common.ErrCodeConflict, err.Error())
		return
	}

	common.SuccessWithMessage(c, item, "添加成功")
}

func (h *DomainHandler) Update(c *gin.Context) {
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

	var req service.UpdateDomainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.ErrCodeParam, "参数验证失败: "+err.Error())
		return
	}

	item, err := h.domainService.Update(userID, uint(idParam), &req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrDomainInvalid):
			common.Fail(c, common.ErrCodeParam, err.Error())
		case errors.Is(err, service.ErrDomainDuplicate):
			common.Fail(c, common.ErrCodeConflict, err.Error())
		default:
			common.Fail(c, common.ErrCodeInternal, err.Error())
		}
		return
	}

	common.SuccessWithMessage(c, item, "更新成功")
}

func (h *DomainHandler) Delete(c *gin.Context) {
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

	if err := h.domainService.Delete(userID, uint(idParam)); err != nil {
		common.Fail(c, common.ErrCodeInternal, err.Error())
		return
	}

	common.SuccessWithMessage(c, nil, "删除成功")
}

func (h *DomainHandler) Check(c *gin.Context) {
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

	item, err := h.domainService.CheckDomain(userID, uint(idParam))
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, err.Error())
		return
	}

	common.SuccessWithMessage(c, item, "检测完成")
}
