package service

import (
	"errors"
	"log"
	"sync"
	"time"

	"task-schedule-server/config"
	"task-schedule-server/internal/middleware"
	"task-schedule-server/internal/model"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type ScheduleUpdater interface {
	UpdateSchedule(domainCron, reminderCron string) error
	GetScheduleInfo() (domainCron, reminderCron string, nextDomainRun, nextReminderRun time.Time)
}

type AuthService struct {
	now             func() time.Time
	attempts        loginWindow
	accountLocks    [64]sync.Mutex
	db              *gorm.DB
	cfg             *config.Config
	telegramService *TelegramService
	schedUpdater    ScheduleUpdater
}

func NewAuthService(db *gorm.DB, cfg *config.Config, telegramService *TelegramService, schedUpdater ScheduleUpdater) *AuthService {
	return &AuthService{
		now:             time.Now,
		db:              db,
		cfg:             cfg,
		telegramService: telegramService,
		schedUpdater:    schedUpdater,
	}
}

func (s *AuthService) SetScheduleUpdater(u ScheduleUpdater) {
	s.schedUpdater = u
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UpdateProfileRequest struct {
	TelegramBotToken      *string `json:"telegramBotToken"`
	TelegramChatID        *string `json:"telegramChatId"`
	TelegramWebhookURL    *string `json:"telegramWebhookUrl"`
	TelegramWebhookSecret *string `json:"telegramWebhookSecret"`
	DefaultReminderDays   *int    `json:"defaultReminderDays"`
	DomainCheckCron       *string `json:"domainCheckCron"`
	ReminderCheckCron     *string `json:"reminderCheckCron"`
	NewPassword           *string `json:"newPassword"`
}

type UserProfileResponse struct {
	ID                    uint      `json:"id"`
	Username              string    `json:"username"`
	TelegramBotToken      string    `json:"telegramBotToken"`
	TelegramChatID        string    `json:"telegramChatId"`
	TelegramWebhookURL    string    `json:"telegramWebhookUrl"`
	TelegramWebhookSecret string    `json:"telegramWebhookSecret"`
	DefaultReminderDays   int       `json:"defaultReminderDays"`
	DomainCheckCron       string    `json:"domainCheckCron"`
	ReminderCheckCron     string    `json:"reminderCheckCron"`
	NextDomainCheck       string    `json:"nextDomainCheck,omitempty"`
	NextReminderCheck     string    `json:"nextReminderCheck,omitempty"`
	CreatedAt             time.Time `json:"createdAt"`
}

func (s *AuthService) Login(req *LoginRequest) (string, *model.User, error) {
	user, err := s.checkPassword(req.Username, req.Password)
	if err != nil {
		return "", nil, err
	}
	token, err := s.generateToken(user)
	if err != nil {
		return "", nil, err
	}
	return token, user, nil
}

func (s *AuthService) GetProfile(userID uint) (*UserProfileResponse, error) {
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, err
	}

	domainCron := user.DomainCheckCron
	if domainCron == "" {
		domainCron = config.DefaultDomainCron
	}
	reminderCron := user.ReminderCheckCron
	if reminderCron == "" {
		reminderCron = "0 8 * * *"
	}

	var nextDomainCheck string
	var nextReminderCheck string
	if s.schedUpdater != nil {
		curD, curR, nextD, nextR := s.schedUpdater.GetScheduleInfo()
		if curD != "" {
			domainCron = curD
		}
		if curR != "" {
			reminderCron = curR
		}
		if !nextD.IsZero() {
			nextDomainCheck = nextD.Format("2006-01-02 15:04:05")
		}
		if !nextR.IsZero() {
			nextReminderCheck = nextR.Format("2006-01-02 15:04:05")
		}
	}

	return &UserProfileResponse{
		ID:                    user.ID,
		Username:              user.Username,
		TelegramBotToken:      user.TelegramBotToken,
		TelegramChatID:        user.TelegramChatID,
		TelegramWebhookURL:    user.TelegramWebhookURL,
		TelegramWebhookSecret: user.TelegramWebhookSecret,
		DefaultReminderDays:   user.DefaultReminderDays,
		DomainCheckCron:       domainCron,
		ReminderCheckCron:     reminderCron,
		NextDomainCheck:       nextDomainCheck,
		NextReminderCheck:     nextReminderCheck,
		CreatedAt:             user.CreatedAt,
	}, nil
}

func (s *AuthService) UpdateProfile(userID uint, req *UpdateProfileRequest) (*UserProfileResponse, error) {
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, err
	}

	// 1. If cron expressions are being updated, validate & dynamically re-schedule first
	targetDomainCron := user.DomainCheckCron
	if targetDomainCron == "" {
		targetDomainCron = config.DefaultDomainCron
	}
	if req.DomainCheckCron != nil {
		targetDomainCron = *req.DomainCheckCron
	}

	targetReminderCron := user.ReminderCheckCron
	if targetReminderCron == "" {
		targetReminderCron = "0 8 * * *"
	}
	if req.ReminderCheckCron != nil {
		targetReminderCron = *req.ReminderCheckCron
	}

	if (req.DomainCheckCron != nil || req.ReminderCheckCron != nil) && s.schedUpdater != nil {
		if err := s.schedUpdater.UpdateSchedule(targetDomainCron, targetReminderCron); err != nil {
			return nil, err
		}
	}

	updates := map[string]interface{}{}
	if req.TelegramBotToken != nil {
		updates["telegram_bot_token"] = *req.TelegramBotToken
		user.TelegramBotToken = *req.TelegramBotToken
	}
	if req.TelegramChatID != nil {
		updates["telegram_chat_id"] = *req.TelegramChatID
		user.TelegramChatID = *req.TelegramChatID
	}
	if req.TelegramWebhookURL != nil {
		updates["telegram_webhook_url"] = *req.TelegramWebhookURL
		user.TelegramWebhookURL = *req.TelegramWebhookURL
	}
	if req.TelegramWebhookSecret != nil {
		updates["telegram_webhook_secret"] = *req.TelegramWebhookSecret
		user.TelegramWebhookSecret = *req.TelegramWebhookSecret
	}
	if req.DefaultReminderDays != nil {
		updates["default_reminder_days"] = *req.DefaultReminderDays
		user.DefaultReminderDays = *req.DefaultReminderDays
	}
	if req.DomainCheckCron != nil {
		updates["domain_check_cron"] = targetDomainCron
		user.DomainCheckCron = targetDomainCron
	}
	if req.ReminderCheckCron != nil {
		updates["reminder_check_cron"] = targetReminderCron
		user.ReminderCheckCron = targetReminderCron
	}
	if req.NewPassword != nil && *req.NewPassword != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(*req.NewPassword), bcrypt.DefaultCost)
		if err != nil {
			return nil, errors.New("密码加密失败")
		}
		updates["password_hash"] = string(hash)
	}

	if len(updates) > 0 {
		if err := s.db.Model(&user).Updates(updates).Error; err != nil {
			return nil, err
		}
	}

	// When user clicks "Save configuration", automatically update Webhook to Telegram
	if user.TelegramBotToken != "" && user.TelegramWebhookURL != "" {
		go func(token, webhookURL, secretToken string) {
			if err := s.telegramService.SetWebhook(token, webhookURL, secretToken); err != nil {
				log.Printf("[AuthService] 点击保存配置更新 Telegram Webhook 失败: %v", err)
			} else {
				log.Printf("[AuthService] 点击保存配置已成功向 Telegram 注册 Webhook: %s (Secret: %s)", webhookURL, secretToken)
			}
		}(user.TelegramBotToken, user.TelegramWebhookURL, user.TelegramWebhookSecret)
	}

	var nextDomainCheck string
	var nextReminderCheck string
	if s.schedUpdater != nil {
		curD, curR, nextD, nextR := s.schedUpdater.GetScheduleInfo()
		if curD != "" {
			targetDomainCron = curD
		}
		if curR != "" {
			targetReminderCron = curR
		}
		if !nextD.IsZero() {
			nextDomainCheck = nextD.Format("2006-01-02 15:04:05")
		}
		if !nextR.IsZero() {
			nextReminderCheck = nextR.Format("2006-01-02 15:04:05")
		}
	}

	return &UserProfileResponse{
		ID:                    user.ID,
		Username:              user.Username,
		TelegramBotToken:      user.TelegramBotToken,
		TelegramChatID:        user.TelegramChatID,
		TelegramWebhookURL:    user.TelegramWebhookURL,
		TelegramWebhookSecret: user.TelegramWebhookSecret,
		DefaultReminderDays:   user.DefaultReminderDays,
		DomainCheckCron:       targetDomainCron,
		ReminderCheckCron:     targetReminderCron,
		NextDomainCheck:       nextDomainCheck,
		NextReminderCheck:     nextReminderCheck,
		CreatedAt:             user.CreatedAt,
	}, nil
}

func (s *AuthService) generateToken(user *model.User) (string, error) {
	claims := middleware.JWTClaims{
		UserID:   user.ID,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.cfg.JWT.Expire)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "task-schedule",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWT.Secret))
}
