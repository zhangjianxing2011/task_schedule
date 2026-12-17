package service

import (
	"errors"
	"strings"
	"time"

	"task-schedule-server/internal/model"

	"gorm.io/gorm"
)

var defaultCategories = []string{"服务器续费", "账号续期", "证书续费", "其他"}

type TodoService struct {
	db *gorm.DB
}

type CategoryItem struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	IsDefault bool   `json:"isDefault"`
	Count     int64  `json:"count"`
}

func NewTodoService(db *gorm.DB) *TodoService {
	return &TodoService{db: db}
}

type CreateTodoRequest struct {
	Title        string     `json:"title" binding:"required"`
	Description  string     `json:"description"`
	Category     string     `json:"category"`
	ExpireAt     time.Time  `json:"expireAt" binding:"required"`
	ReminderDays int        `json:"reminderDays"`
	RemindAt     *time.Time `json:"remindAt"` // 精准提醒时间 (年月日时分)
}

type UpdateTodoRequest struct {
	Title        *string    `json:"title"`
	Description  *string    `json:"description"`
	Category     *string    `json:"category"`
	ExpireAt     *time.Time `json:"expireAt"`
	ReminderDays *int       `json:"reminderDays"`
	RemindAt     *time.Time `json:"remindAt"` // 精准提醒时间 (年月日时分)
	Status       *string    `json:"status"`
}

type TodoListResponse struct {
	Total int64        `json:"total"`
	Items []model.Todo `json:"items"`
}

func (s *TodoService) Create(userID uint, req *CreateTodoRequest) (*model.Todo, error) {
	reminderDays := req.ReminderDays
	if reminderDays <= 0 {
		reminderDays = 3
	}

	category := strings.TrimSpace(req.Category)
	if category == "" {
		category = "其他"
	} else {
		s.ensureCategoryExists(userID, category)
	}

	item := model.Todo{
		UserID:       userID,
		Title:        req.Title,
		Description:  req.Description,
		Category:     category,
		ExpireAt:     req.ExpireAt,
		ReminderDays: reminderDays,
		RemindAt:     req.RemindAt,
		Status:       "pending",
	}

	if err := s.db.Create(&item).Error; err != nil {
		return nil, err
	}

	return &item, nil
}

func (s *TodoService) List(userID uint, page, pageSize int, status, category, search string) (*TodoListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	// First auto-expire overdue pending tasks
	s.db.Model(&model.Todo{}).
		Where("user_id = ? AND status = ? AND expire_at < ?", userID, "pending", time.Now()).
		Update("status", "expired")

	query := s.db.Model(&model.Todo{}).Where("user_id = ?", userID)

	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}
	if category != "" && category != "all" {
		query = query.Where("category = ?", category)
	}
	if search != "" {
		query = query.Where("(title LIKE ? OR description LIKE ?)", "%"+search+"%", "%"+search+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	var items []model.Todo
	offset := (page - 1) * pageSize
	if err := query.Order("expire_at ASC, id DESC").Offset(offset).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, err
	}

	return &TodoListResponse{
		Total: total,
		Items: items,
	}, nil
}

func (s *TodoService) Update(userID, id uint, req *UpdateTodoRequest) (*model.Todo, error) {
	var item model.Todo
	if err := s.db.Where("id = ? AND user_id = ?", id, userID).First(&item).Error; err != nil {
		return nil, errors.New("事项不存在")
	}

	updates := map[string]interface{}{}
	if req.Title != nil {
		updates["title"] = *req.Title
		item.Title = *req.Title
	}
	if req.Description != nil {
		updates["description"] = *req.Description
		item.Description = *req.Description
	}
	if req.Category != nil {
		cat := strings.TrimSpace(*req.Category)
		if cat != "" {
			s.ensureCategoryExists(userID, cat)
			updates["category"] = cat
			item.Category = cat
		}
	}
	if req.ExpireAt != nil {
		updates["expire_at"] = *req.ExpireAt
		item.ExpireAt = *req.ExpireAt
	}
	if req.ReminderDays != nil {
		updates["reminder_days"] = *req.ReminderDays
		item.ReminderDays = *req.ReminderDays
	}
	if req.RemindAt != nil {
		updates["remind_at"] = *req.RemindAt
		item.RemindAt = req.RemindAt
		// Reset reminded_at so it can trigger once at the new time
		updates["reminded_at"] = nil
		item.RemindedAt = nil
	}
	if req.Status != nil {
		updates["status"] = *req.Status
		item.Status = *req.Status
	}

	if len(updates) > 0 {
		if err := s.db.Model(&item).Updates(updates).Error; err != nil {
			return nil, err
		}
	}

	return &item, nil
}

func (s *TodoService) MarkDone(userID, id uint) (*model.Todo, error) {
	var item model.Todo
	if err := s.db.Where("id = ? AND user_id = ?", id, userID).First(&item).Error; err != nil {
		return nil, errors.New("事项不存在")
	}

	item.Status = "done"
	if err := s.db.Model(&item).Update("status", "done").Error; err != nil {
		return nil, err
	}

	return &item, nil
}

func (s *TodoService) Delete(userID, id uint) error {
	result := s.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Todo{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("事项不存在")
	}
	return nil
}

func (s *TodoService) ensureCategoryExists(userID uint, name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	for _, d := range defaultCategories {
		if strings.EqualFold(d, name) {
			return
		}
	}
	var existing model.TodoCategory
	if err := s.db.Where("user_id = ? AND name = ?", userID, name).First(&existing).Error; err != nil {
		s.db.Create(&model.TodoCategory{
			UserID: userID,
			Name:   name,
		})
	}
}

func (s *TodoService) ListCategories(userID uint) ([]CategoryItem, error) {
	type catCount struct {
		Category string
		Count    int64
	}
	var counts []catCount
	s.db.Model(&model.Todo{}).
		Select("category, count(*) as count").
		Where("user_id = ?", userID).
		Group("category").
		Scan(&counts)

	countMap := make(map[string]int64)
	for _, c := range counts {
		countMap[c.Category] = c.Count
	}

	var customCategories []model.TodoCategory
	s.db.Where("user_id = ?", userID).Order("id ASC").Find(&customCategories)

	seen := make(map[string]bool)
	var result []CategoryItem

	// 1. Default categories
	for _, d := range defaultCategories {
		seen[d] = true
		result = append(result, CategoryItem{
			ID:        0,
			Name:      d,
			IsDefault: true,
			Count:     countMap[d],
		})
	}

	// 2. Custom categories
	for _, c := range customCategories {
		if !seen[c.Name] {
			seen[c.Name] = true
			result = append(result, CategoryItem{
				ID:        c.ID,
				Name:      c.Name,
				IsDefault: false,
				Count:     countMap[c.Name],
			})
		}
	}

	// 3. Existing todo categories that might not be in defaults or custom
	for _, c := range counts {
		if c.Category != "" && !seen[c.Category] {
			seen[c.Category] = true
			result = append(result, CategoryItem{
				ID:        0,
				Name:      c.Category,
				IsDefault: false,
				Count:     c.Count,
			})
		}
	}

	return result, nil
}

func (s *TodoService) CreateCategory(userID uint, name string) (*CategoryItem, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("分类名称不能为空")
	}
	if len([]rune(name)) > 50 {
		return nil, errors.New("分类名称不能超过 50 个字符")
	}

	for _, d := range defaultCategories {
		if strings.EqualFold(d, name) {
			return &CategoryItem{
				ID:        0,
				Name:      d,
				IsDefault: true,
			}, nil
		}
	}

	var existing model.TodoCategory
	if err := s.db.Where("user_id = ? AND name = ?", userID, name).First(&existing).Error; err == nil {
		return &CategoryItem{
			ID:        existing.ID,
			Name:      existing.Name,
			IsDefault: false,
		}, nil
	}

	newCat := model.TodoCategory{
		UserID: userID,
		Name:   name,
	}
	if err := s.db.Create(&newCat).Error; err != nil {
		return nil, err
	}

	return &CategoryItem{
		ID:        newCat.ID,
		Name:      newCat.Name,
		IsDefault: false,
		Count:     0,
	}, nil
}

func (s *TodoService) DeleteCategory(userID uint, id uint) error {
	var item model.TodoCategory
	if err := s.db.Where("id = ? AND user_id = ?", id, userID).First(&item).Error; err != nil {
		return errors.New("分类不存在")
	}
	return s.db.Delete(&item).Error
}
