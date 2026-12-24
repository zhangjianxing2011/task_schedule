package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"task-schedule-server/internal/model"

	"gorm.io/gorm"
)

type DomainService struct {
	db                   *gorm.DB
	sslCheck, whoisCheck domainProbe
	notify               *NotificationService
}

func NewDomainService(db *gorm.DB) *DomainService {
	return &DomainService{db: db, sslCheck: CheckSSL, whoisCheck: CheckWhois, notify: NewNotificationService(db, NewTelegramService())}
}

// SetCheckProbes overrides SSL and WHOIS probes (used in tests).
func (s *DomainService) SetCheckProbes(ssl, whois func(string) (*time.Time, error)) {
	if ssl != nil {
		s.sslCheck = ssl
	}
	if whois != nil {
		s.whoisCheck = whois
	}
}

var (
	ErrDomainNotFound  = errors.New("域名记录不存在")
	ErrDomainInvalid   = errors.New("域名格式不正确")
	ErrDomainDuplicate = errors.New("该域名已存在")
)

type CreateDomainRequest struct {
	Domain       string `json:"domain" binding:"required"`
	Remark       string `json:"remark" binding:"max=500"`
	ReminderDays int    `json:"reminderDays"`
}

type UpdateDomainRequest struct {
	Domain       *string `json:"domain"`
	Remark       *string `json:"remark" binding:"omitempty,max=500"`
	ReminderDays *int    `json:"reminderDays"`
	Enabled      *bool   `json:"enabled"`
}

type DomainListResponse struct {
	Total int64          `json:"total"`
	Items []model.Domain `json:"items"`
}

func (s *DomainService) Create(userID uint, req *CreateDomainRequest) (*model.Domain, error) {
	item, err := s.create(userID, req)
	if err == nil {
		go s.CheckDomain(userID, item.ID)
	}
	return item, err
}

func (s *DomainService) create(userID uint, req *CreateDomainRequest) (*model.Domain, error) {
	cleaned := CleanDomain(req.Domain)
	if cleaned == "" || len(cleaned) > 255 {
		return nil, ErrDomainInvalid
	}

	var count int64
	if err := s.db.Model(&model.Domain{}).Where("user_id = ? AND domain = ?", userID, cleaned).Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, ErrDomainDuplicate
	}

	reminderDays := req.ReminderDays
	if reminderDays <= 0 {
		reminderDays = 7
	}

	item := model.Domain{
		UserID:       userID,
		Domain:       cleaned,
		Remark:       strings.TrimSpace(req.Remark),
		ReminderDays: reminderDays,
		Enabled:      true,
	}

	if err := s.db.Create(&item).Error; err != nil {
		return nil, err
	}

	return &item, nil
}

func parseDomainTimeParam(s string, isEnd bool) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	formats := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
	}
	for _, f := range formats {
		if t, err := time.ParseInLocation(f, s, time.Local); err == nil {
			if isEnd && f == "2006-01-02" {
				return t.Add(23*time.Hour + 59*time.Minute + 59*time.Second), true
			}
			return t, true
		}
	}
	return time.Time{}, false
}

func (s *DomainService) List(userID uint, page, pageSize int, search, status, startTime, endTime string) (*DomainListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	query := s.db.Model(&model.Domain{}).Where("user_id = ?", userID)
	if search != "" {
		query = query.Where("domain LIKE ?", "%"+search+"%")
	}

	now := time.Now()
	switch status {
	case "enabled":
		query = query.Where("enabled = ?", true)
	case "disabled":
		query = query.Where("enabled = ?", false)
	case "ssl_expiring":
		soon30Days := now.AddDate(0, 0, 30)
		query = query.Where("ssl_expire_at IS NOT NULL AND ssl_expire_at <= ? AND ssl_expire_at >= ?", soon30Days, now)
	case "ssl_expired":
		query = query.Where("ssl_expire_at IS NOT NULL AND ssl_expire_at < ?", now)
	}

	if tStart, ok := parseDomainTimeParam(startTime, false); ok {
		query = query.Where("ssl_expire_at >= ?", tStart)
	}
	if tEnd, ok := parseDomainTimeParam(endTime, true); ok {
		query = query.Where("ssl_expire_at <= ?", tEnd)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	var items []model.Domain
	offset := (page - 1) * pageSize
	if err := query.Order("id DESC").Offset(offset).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, err
	}

	return &DomainListResponse{
		Total: total,
		Items: items,
	}, nil
}

func (s *DomainService) Update(userID, id uint, req *UpdateDomainRequest) (*model.Domain, error) {
	item, domainChanged, err := s.update(userID, id, req)
	if err == nil && domainChanged && item.Enabled {
		go s.CheckDomain(userID, item.ID)
	}
	return item, err
}

func (s *DomainService) update(userID, id uint, req *UpdateDomainRequest) (*model.Domain, bool, error) {
	var item model.Domain
	if err := s.db.Where("id = ? AND user_id = ?", id, userID).First(&item).Error; err != nil {
		return nil, false, ErrDomainNotFound
	}

	updates := map[string]interface{}{}
	domainChanged := false
	if req.Domain != nil {
		cleaned := CleanDomain(*req.Domain)
		if cleaned == "" || len(cleaned) > 255 {
			return nil, false, ErrDomainInvalid
		}
		if cleaned != item.Domain {
			var count int64
			if err := s.db.Model(&model.Domain{}).
				Where("user_id = ? AND domain = ? AND id != ?", userID, cleaned, item.ID).
				Count(&count).Error; err != nil {
				return nil, false, err
			}
			if count > 0 {
				return nil, false, ErrDomainDuplicate
			}

			domainChanged = true
			item.Domain = cleaned
			item.SSLExpireAt = nil
			item.DomainExpireAt = nil
			item.LastCheckedAt = nil
			item.CheckError = ""

			updates["domain"] = cleaned
			updates["ssl_expire_at"] = nil
			updates["domain_expire_at"] = nil
			updates["last_checked_at"] = nil
			updates["check_error"] = ""
		}
	}

	if req.Remark != nil {
		item.Remark = strings.TrimSpace(*req.Remark)
		updates["remark"] = item.Remark
	}
	if req.ReminderDays != nil {
		updates["reminder_days"] = *req.ReminderDays
		item.ReminderDays = *req.ReminderDays
	}
	if req.Enabled != nil {
		updates["enabled"] = *req.Enabled
		item.Enabled = *req.Enabled
	}

	if len(updates) > 0 {
		if err := s.db.Model(&item).Updates(updates).Error; err != nil {
			return nil, false, err
		}
	}

	return &item, domainChanged, nil
}

func (s *DomainService) Delete(userID, id uint) error {
	result := s.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Domain{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("域名记录不存在")
	}
	return nil
}

func (s *DomainService) CheckDomain(userID, id uint) (*model.Domain, error) {
	var item model.Domain
	if err := s.db.Where("id = ? AND user_id = ?", id, userID).First(&item).Error; err != nil {
		return nil, errors.New("域名记录不存在")
	}
	return s.checkDomainItem(userID, id, item, true)
}

// CheckDomainScheduled updates SSL daily, but refreshes WHOIS only when the
// expiry is unknown or close enough to the configured reminder window.
func (s *DomainService) CheckDomainScheduled(userID, id uint) (*model.Domain, error) {
	var item model.Domain
	if err := s.db.Where("id = ? AND user_id = ?", id, userID).First(&item).Error; err != nil {
		return nil, errors.New("域名记录不存在")
	}
	return s.checkDomainItem(userID, id, item, shouldRefreshWhois(item, time.Now()))
}

func shouldRefreshWhois(item model.Domain, now time.Time) bool {
	if item.DomainExpireAt == nil {
		return true
	}
	reminderDays := item.ReminderDays
	if reminderDays <= 0 {
		reminderDays = 7
	}
	remainingDays := int(item.DomainExpireAt.Sub(now).Hours() / 24)
	// Refresh once on the day before the reminder window starts. The next
	// reminder scan can then use the freshly fetched WHOIS expiry without
	// querying WHOIS on every day of the reminder window.
	return remainingDays == reminderDays+1
}

func (s *DomainService) checkDomainItem(userID, id uint, item model.Domain, refreshWhois bool) (*model.Domain, error) {
	var whoisProbe domainProbe
	if refreshWhois {
		whoisProbe = s.whoisCheck
	}

	ssl, who := runProbes(item.Domain, whoisRequestTimeout, s.sslCheck, whoisProbe)
	updates := map[string]any{"last_checked_at": time.Now()}
	var failures []string
	if ssl.expiry != nil {
		updates["ssl_expire_at"] = *ssl.expiry
	}
	if ssl.err != nil {
		failures = append(failures, fmt.Sprintf("SSL: %s", probeFailure(ssl.err)))
	}
	if who.expiry != nil {
		updates["domain_expire_at"] = *who.expiry
	}
	if who.err != nil {
		failures = append(failures, fmt.Sprintf("WHOIS: %s", probeFailure(who.err)))
	}
	if !refreshWhois && item.CheckError != "" {
		for _, previous := range strings.Split(item.CheckError, " | ") {
			if strings.HasPrefix(previous, "WHOIS:") {
				failures = append(failures, previous)
			}
		}
	}
	updates["check_error"] = strings.Join(failures, " | ")
	// Save only probe data. A concurrent edit, domain change, or deletion must survive a slow check.
	result := s.db.Model(&model.Domain{}).Where("id = ? AND user_id = ? AND domain = ?", id, userID, item.Domain).Updates(updates)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		var current model.Domain
		if err := s.db.Where("id = ? AND user_id = ?", id, userID).First(&current).Error; err == nil {
			return &current, nil
		}
		return nil, ErrDomainNotFound
	}
	var current model.Domain
	if err := s.db.Where("id = ? AND user_id = ?", id, userID).First(&current).Error; err != nil {
		return nil, err
	}
	if current.Enabled && current.CheckError != "" {
		s.notify.domainFailure(current)
	}
	return &current, nil
}
