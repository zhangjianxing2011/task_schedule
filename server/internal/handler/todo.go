package handler

import (
	"strconv"

	"task-schedule-server/internal/common"
	"task-schedule-server/internal/middleware"
	"task-schedule-server/internal/service"

	"github.com/gin-gonic/gin"
)

type TodoHandler struct {
	todoService *service.TodoService
}

func NewTodoHandler(todoService *service.TodoService) *TodoHandler {
	return &TodoHandler{todoService: todoService}
}

func (h *TodoHandler) List(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未授权")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	status := c.Query("status")
	category := c.Query("category")
	search := c.Query("search")

	res, err := h.todoService.List(userID, page, pageSize, status, category, search)
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, "查询失败: "+err.Error())
		return
	}

	common.Success(c, res)
}

func (h *TodoHandler) Create(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未授权")
		return
	}

	var req service.CreateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.ErrCodeParam, "参数验证失败: "+err.Error())
		return
	}

	item, err := h.todoService.Create(userID, &req)
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, err.Error())
		return
	}

	common.SuccessWithMessage(c, item, "创建成功")
}

func (h *TodoHandler) Update(c *gin.Context) {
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

	var req service.UpdateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.ErrCodeParam, "参数验证失败: "+err.Error())
		return
	}

	item, err := h.todoService.Update(userID, uint(idParam), &req)
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, err.Error())
		return
	}

	common.SuccessWithMessage(c, item, "更新成功")
}

func (h *TodoHandler) MarkDone(c *gin.Context) {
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

	item, err := h.todoService.MarkDone(userID, uint(idParam))
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, err.Error())
		return
	}

	common.SuccessWithMessage(c, item, "已标记为完成")
}

func (h *TodoHandler) Delete(c *gin.Context) {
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

	if err := h.todoService.Delete(userID, uint(idParam)); err != nil {
		common.Fail(c, common.ErrCodeInternal, err.Error())
		return
	}

	common.SuccessWithMessage(c, nil, "删除成功")
}

func (h *TodoHandler) ListCategories(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未授权")
		return
	}

	cats, err := h.todoService.ListCategories(userID)
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, "获取分类失败: "+err.Error())
		return
	}

	common.Success(c, cats)
}

type CreateCategoryRequest struct {
	Name string `json:"name" binding:"required"`
}

func (h *TodoHandler) CreateCategory(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		common.Fail(c, common.ErrCodeUnauthorized, "未授权")
		return
	}

	var req CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.ErrCodeParam, "分类名称不能为空")
		return
	}

	cat, err := h.todoService.CreateCategory(userID, req.Name)
	if err != nil {
		common.Fail(c, common.ErrCodeInternal, err.Error())
		return
	}

	common.SuccessWithMessage(c, cat, "分类创建成功")
}

func (h *TodoHandler) DeleteCategory(c *gin.Context) {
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

	if err := h.todoService.DeleteCategory(userID, uint(idParam)); err != nil {
		common.Fail(c, common.ErrCodeInternal, err.Error())
		return
	}

	common.SuccessWithMessage(c, nil, "分类删除成功")
}
