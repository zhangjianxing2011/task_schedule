package service

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"task-schedule-server/internal/model"

	"gorm.io/gorm"
)

type TelegramBotService struct {
	auth            *AuthService
	db              *gorm.DB
	telegramService *TelegramService
	domainService   *DomainService
	todoService     *TodoService
}

func NewTelegramBotService(
	db *gorm.DB,
	telegramService *TelegramService,
	domainService *DomainService,
	todoService *TodoService,
	auth *AuthService,
) *TelegramBotService {
	return &TelegramBotService{
		auth:            auth,
		db:              db,
		telegramService: telegramService,
		domainService:   domainService,
		todoService:     todoService,
	}
}

type TelegramUpdate struct {
	UpdateID int              `json:"update_id"`
	Message  *TelegramMessage `json:"message"`
}

type TelegramMessage struct {
	MessageID int          `json:"message_id"`
	From      TelegramUser `json:"from"`
	Chat      TelegramChat `json:"chat"`
	Text      string       `json:"text"`
	Date      int64        `json:"date"`
}

type TelegramUser struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	Username  string `json:"username"`
}

type TelegramChat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

func GetDefaultTelegramKeyboard() map[string]interface{} {
	return map[string]interface{}{
		"keyboard": [][]map[string]string{
			{{"text": "🌐 域名列表"}, {"text": "➕ 添加域名"}},
			{{"text": "📋 待办列表"}, {"text": "➕ 添加待办"}},
			{{"text": "❓ 帮助菜单"}},
		},
		"resize_keyboard": true,
		"persistent":      true,
	}
}

// ProcessUpdate handles incoming updates from Telegram webhook with strict user isolation
func (s *TelegramBotService) ProcessUpdate(update *TelegramUpdate, matchedUser *model.User) error {
	if update == nil || update.Message == nil {
		return nil
	}

	msg := update.Message
	text := strings.TrimSpace(msg.Text)
	chatIDStr := strconv.FormatInt(msg.Chat.ID, 10)
	if text == "" {
		return nil
	}

	var user model.User
	var botToken string

	if matchedUser != nil {
		botToken = matchedUser.TelegramBotToken
		// If matchedUser already has a chatID bound, verify that it matches
		if matchedUser.TelegramChatID == chatIDStr {
			user = *matchedUser
		} else {
			// Sender's chatID does not match the bound chatID for this user's dedicated bot
			if strings.HasPrefix(text, "/bind") {
				s.handleBindCommand(chatIDStr, text, botToken)
				return nil
			}

			if matchedUser.TelegramChatID == "" {
				// The user configured the bot in settings, but hasn't bound their chatID yet
				reply := fmt.Sprintf(
					"👋 *你好！欢迎使用 Task Schedule 助手*\n━━━━━━━━━━━━━━\n你的 Telegram Chat ID 为: `%s`\n\n📌 此 Bot 已关联系统用户 *%s*。\n请发送如下命令完成身份验证与绑定：\n`/bind %s 你的密码`",
					chatIDStr,
					matchedUser.Username,
					matchedUser.Username,
				)
				s.telegramService.SendMessage(botToken, chatIDStr, reply)
				return nil
			}

			// Someone else is chatting with matchedUser's private bot! Block & protect data isolation!
			reply := fmt.Sprintf(
				"⚠️ *未授权访问 (用户数据隔离拦截)*\n━━━━━━━━━━━━━━\n此 Bot 为系统用户 *%s* 的专属通知通道。\n\n当前 Chat ID (`%s`) 未获得授权，无法访问该账号的数据。\n\n若你为该账号所有者，请输入 `/bind 用户名 密码` 重新验证绑定。",
				matchedUser.Username,
				chatIDStr,
			)
			s.telegramService.SendMessage(botToken, chatIDStr, reply)
			return nil
		}
	} else {
		// Fallback: No secret token provided, look up by chat ID in database
		err := s.db.Where("telegram_chat_id = ?", chatIDStr).First(&user).Error
		if err != nil {
			if strings.HasPrefix(text, "/bind") {
				s.handleBindCommand(chatIDStr, text, "")
				return nil
			}

			reply := fmt.Sprintf(
				"👋 *你好！欢迎使用 Task Schedule 助手*\n━━━━━━━━━━━━━━\n你的 Telegram Chat ID 为: `%s`\n\n⚠️ *当前尚未关联任何系统账号*。\n\n请在 Web 控制台「系统设置」中填入此 Chat ID 并保存，或直接在此发送：\n`/bind 你的用户名 你的密码`",
				chatIDStr,
			)
			var anyUserWithBot model.User
			if s.db.Where("telegram_bot_token != ''").First(&anyUserWithBot).Error == nil {
				s.telegramService.SendMessage(anyUserWithBot.TelegramBotToken, chatIDStr, reply)
			}
			return nil
		}
		botToken = user.TelegramBotToken
	}

	if botToken == "" {
		log.Printf("[TelegramBot] 用户 %s 未配置 Bot Token", user.Username)
		return nil
	}

	// 2. Check if user is in an active interactive session (valid for 60s)
	session, hasActiveSession := GlobalTelegramSession.Get(chatIDStr)

	// If session expired and user didn't type a root command
	if !hasActiveSession && GlobalTelegramSession.HasExpired(chatIDStr) {
		GlobalTelegramSession.Clear(chatIDStr)
		if !strings.HasPrefix(text, "/") && !strings.Contains(text, "列表") && !strings.Contains(text, "添加") && !strings.Contains(text, "菜单") {
			s.telegramService.SendMessageWithKeyboard(
				botToken,
				chatIDStr,
				"⌛ *操作已超时*（有效期 60 秒），已自动取消。\n请点击下方按钮或输入指令重新操作。",
				GetDefaultTelegramKeyboard(),
			)
			return nil
		}
	}

	// 3. If in active session, handle interactive step
	if hasActiveSession {
		if text == "/cancel" || text == "取消" {
			GlobalTelegramSession.Clear(chatIDStr)
			s.telegramService.SendMessageWithKeyboard(
				botToken,
				chatIDStr,
				"🚫 已取消当前操作。",
				GetDefaultTelegramKeyboard(),
			)
			return nil
		}

		switch session.Step {
		case "WAIT_DOMAIN":
			s.handleStepWaitDomain(&user, chatIDStr, text)
			return nil
		case "WAIT_TODO_TITLE":
			s.handleStepWaitTodoTitle(&user, chatIDStr, text, session)
			return nil
		case "WAIT_TODO_DATE":
			s.handleStepWaitTodoDate(&user, chatIDStr, text, session)
			return nil
		}
	}

	// 4. Handle Root Commands & Menu Buttons
	switch {
	case text == "/start" || text == "/help" || text == "❓ 帮助菜单":
		s.handleHelp(&user, chatIDStr)

	case text == "🌐 域名列表" || text == "/domain" || text == "/domains" || text == "/domain list":
		s.handleListDomains(&user, chatIDStr)

	case text == "➕ 添加域名" || text == "/domain add":
		s.startAddDomainSession(&user, chatIDStr)

	case strings.HasPrefix(text, "/domain add "):
		domainArg := strings.TrimSpace(strings.TrimPrefix(text, "/domain add "))
		s.handleStepWaitDomain(&user, chatIDStr, domainArg)

	case text == "📋 待办列表" || text == "/todo" || text == "/todos" || text == "/todo list":
		s.handleListTodos(&user, chatIDStr)

	case text == "➕ 添加待办" || text == "/todo add":
		s.startAddTodoSession(&user, chatIDStr)

	case strings.HasPrefix(text, "/todo add "):
		todoArg := strings.TrimSpace(strings.TrimPrefix(text, "/todo add "))
		s.handleQuickAddTodo(&user, chatIDStr, todoArg)

	default:
		s.telegramService.SendMessageWithKeyboard(
			botToken,
			chatIDStr,
			fmt.Sprintf("💡 收到指令: `%s`\n请输入 `/help` 查看帮助，或使用下方快捷按钮操作。", text),
			GetDefaultTelegramKeyboard(),
		)
	}

	return nil
}

func (s *TelegramBotService) handleBindCommand(chatIDStr, text, botTokenHint string) {
	sendMsg := func(token, reply string) {
		if token != "" {
			s.telegramService.SendMessage(token, chatIDStr, reply)
			return
		}
		if botTokenHint != "" {
			s.telegramService.SendMessage(botTokenHint, chatIDStr, reply)
			return
		}
		var anyUser model.User
		if s.db.Where("telegram_bot_token != ''").First(&anyUser).Error == nil {
			s.telegramService.SendMessage(anyUser.TelegramBotToken, chatIDStr, reply)
		}
	}

	parts := strings.Fields(text)
	if len(parts) < 3 {
		sendMsg(botTokenHint, "⚠️ 绑定格式错误。正确格式为：\n`/bind 用户名 密码`\n\n例如：`/bind admin 123456`")
		return
	}

	if retry := s.auth.attempts.take("chat:"+chatIDStr, s.auth.now()); retry > 0 {
		sendMsg(botTokenHint, fmt.Sprintf("绑定过于频繁，请在 %d 秒后重试", retry))
		return
	}
	targetUser, err := s.auth.checkPassword(parts[1], parts[2])
	if err != nil {
		var limit *LoginLimit
		switch {
		case errors.As(err, &limit):
			sendMsg(botTokenHint, limit.Error())
		case errors.Is(err, ErrCredentials):
			sendMsg(botTokenHint, "❌ 绑定失败，用户名或密码错误。")
		default:
			sendMsg(botTokenHint, "绑定服务暂时不可用，请稍后再试。")
		}
		return
	}
	if err := s.db.Model(targetUser).Update("telegram_chat_id", chatIDStr).Error; err != nil {
		sendMsg(botTokenHint, "绑定失败，请稍后再试。")
		return
	}

	successMsg := fmt.Sprintf(
		"🎉 *绑定成功！*\n━━━━━━━━━━━━━━\n你好 *%s*！你的 Telegram 已成功绑定到 Task Schedule。\n\n你现在可以直接通过下方菜单管理域名监控与待办事项！",
		targetUser.Username,
	)
	tokenToUse := targetUser.TelegramBotToken
	if tokenToUse == "" {
		tokenToUse = botTokenHint
	}
	s.telegramService.SendMessageWithKeyboard(tokenToUse, chatIDStr, successMsg, GetDefaultTelegramKeyboard())
}

func (s *TelegramBotService) handleHelp(user *model.User, chatID string) {
	msg := fmt.Sprintf(
		"🤖 *Task Schedule 机器人助手*\n━━━━━━━━━━━━━━\n你好 *%s*！欢迎使用 Task Schedule 智能助理。\n\n你可以随时点击下方快捷按钮或输入命令：\n\n🌐 *域名监控*:\n• 点击「🌐 域名列表」或输入 `/domains`\n• 点击「➕ 添加域名」或输入 `/domain add <域名>`\n\n📋 *待办事项*:\n• 点击「📋 待办列表」或输入 `/todos`\n• 点击「➕ 添加待办」或输入 `/todo add <标题>`\n\n💡 *交互会话*: 点击添加后，机器人会提示你输入内容，每一步*有效期为 60 秒*，超时将自动取消。",
		user.Username,
	)
	s.telegramService.SendMessageWithKeyboard(user.TelegramBotToken, chatID, msg, GetDefaultTelegramKeyboard())
}

func (s *TelegramBotService) handleListDomains(user *model.User, chatID string) {
	var domains []model.Domain
	if err := s.db.Where("user_id = ?", user.ID).Order("id DESC").Find(&domains).Error; err != nil {
		s.telegramService.SendMessage(user.TelegramBotToken, chatID, "❌ 查询域名失败: "+err.Error())
		return
	}

	if len(domains) == 0 {
		s.telegramService.SendMessageWithKeyboard(
			user.TelegramBotToken,
			chatID,
			"🌐 暂无监控中的域名。\n你可以点击下方「➕ 添加域名」开始监控！",
			GetDefaultTelegramKeyboard(),
		)
		return
	}

	now := time.Now()
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("🌐 *监控中的域名列表* (共 %d 个)\n━━━━━━━━━━━━━━\n", len(domains)))

	for i, d := range domains {
		sslText := "未检测"
		if d.SSLExpireAt != nil {
			remDays := int(d.SSLExpireAt.Sub(now).Hours() / 24)
			if remDays < 0 {
				sslText = fmt.Sprintf("已过期 (%s)", d.SSLExpireAt.Format("2006-01-02"))
			} else {
				sslText = fmt.Sprintf("剩余 %d 天 (%s)", remDays, d.SSLExpireAt.Format("2006-01-02"))
			}
		}

		whoisText := "未检测"
		if d.DomainExpireAt != nil {
			remDays := int(d.DomainExpireAt.Sub(now).Hours() / 24)
			if remDays < 0 {
				whoisText = fmt.Sprintf("已到期 (%s)", d.DomainExpireAt.Format("2006-01-02"))
			} else {
				whoisText = fmt.Sprintf("剩余 %d 天 (%s)", remDays, d.DomainExpireAt.Format("2006-01-02"))
			}
		}

		sb.WriteString(fmt.Sprintf(
			"*%d. `%s`*\n🔒 SSL: %s\n📅 注册: %s\n\n",
			i+1, d.Domain, sslText, whoisText,
		))
	}

	s.telegramService.SendMessageWithKeyboard(user.TelegramBotToken, chatID, sb.String(), GetDefaultTelegramKeyboard())
}

func (s *TelegramBotService) startAddDomainSession(user *model.User, chatID string) {
	GlobalTelegramSession.Set(chatID, &UserSessionState{
		UserID:    user.ID,
		ChatID:    chatID,
		Step:      "WAIT_DOMAIN",
		Data:      make(map[string]string),
		ExpiresAt: time.Now().Add(60 * time.Second),
	})

	prompt := "🌐 *添加域名监控*\n━━━━━━━━━━━━━━\n请输入要监控的域名（例如: `tzkl100.com` 或 `https://example.com`）：\n\n⏱️ *请在 60 秒内回复，超时自动取消*\n（回复 `/cancel` 可随时取消）"
	s.telegramService.SendMessage(user.TelegramBotToken, chatID, prompt)
}

func (s *TelegramBotService) handleStepWaitDomain(user *model.User, chatID, input string) {
	cleaned := CleanDomain(input)
	if cleaned == "" {
		s.telegramService.SendMessage(user.TelegramBotToken, chatID, "❌ 域名格式不正确，请重新输入（或输入 /cancel 取消）：")
		return
	}

	GlobalTelegramSession.Clear(chatID)

	item, err := s.domainService.create(user.ID, &CreateDomainRequest{
		Domain:       cleaned,
		ReminderDays: user.DefaultReminderDays,
	})
	if err != nil {
		s.telegramService.SendMessageWithKeyboard(
			user.TelegramBotToken,
			chatID,
			"❌ 添加失败: "+err.Error(),
			GetDefaultTelegramKeyboard(),
		)
		return
	}

	initialMsg := fmt.Sprintf(
		"✅ *域名 `%s` 已成功添加到监控！*\n━━━━━━━━━━━━━━\n• 提醒阈值: 到期前 %d 天\n• 巡检模式: 每天自动检测 SSL 证书与注册期\n\n🔍 正在执行首次在线巡检，请稍候...",
		item.Domain,
		item.ReminderDays,
	)
	s.telegramService.SendMessage(user.TelegramBotToken, chatID, initialMsg)

	// Run inspection and send result update
	go func() {
		updated, err := s.domainService.CheckDomain(user.ID, item.ID)
		if err != nil {
			s.telegramService.SendMessageWithKeyboard(
				user.TelegramBotToken,
				chatID,
				fmt.Sprintf("⚠️ 域名 `%s` 首次检测遇到问题: %v", item.Domain, err),
				GetDefaultTelegramKeyboard(),
			)
			return
		}

		// CheckDomain already notifies the owner of a failed first inspection.
		if updated.CheckError != "" {
			return
		}
		sslInfo := "未能获取"
		if updated.SSLExpireAt != nil {
			remDays := int(updated.SSLExpireAt.Sub(time.Now()).Hours() / 24)
			sslInfo = fmt.Sprintf("%s (剩余 %d 天)", updated.SSLExpireAt.Format("2006-01-02"), remDays)
		}

		whoisInfo := "未能获取"
		if updated.DomainExpireAt != nil {
			remDays := int(updated.DomainExpireAt.Sub(time.Now()).Hours() / 24)
			whoisInfo = fmt.Sprintf("%s (剩余 %d 天)", updated.DomainExpireAt.Format("2006-01-02"), remDays)
		}

		resMsg := fmt.Sprintf(
			"🎉 *域名 `%s` 首次巡检完成！*\n━━━━━━━━━━━━━━\n🔒 *SSL 证书到期*: %s\n📅 *域名注册到期*: %s",
			updated.Domain, sslInfo, whoisInfo,
		)
		s.telegramService.SendMessageWithKeyboard(user.TelegramBotToken, chatID, resMsg, GetDefaultTelegramKeyboard())
	}()
}

func (s *TelegramBotService) handleListTodos(user *model.User, chatID string) {
	var todos []model.Todo
	if err := s.db.Where("user_id = ? AND status = ?", user.ID, "pending").Order("expire_at ASC").Find(&todos).Error; err != nil {
		s.telegramService.SendMessage(user.TelegramBotToken, chatID, "❌ 查询待办失败: "+err.Error())
		return
	}

	if len(todos) == 0 {
		s.telegramService.SendMessageWithKeyboard(
			user.TelegramBotToken,
			chatID,
			"📋 暂无进行中的待办事项。\n你可以点击下方「➕ 添加待办」快速创建任务！",
			GetDefaultTelegramKeyboard(),
		)
		return
	}

	now := time.Now()
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📋 *进行中的待办事项* (共 %d 个)\n━━━━━━━━━━━━━━\n", len(todos)))

	for i, t := range todos {
		remDays := int(t.ExpireAt.Sub(now).Hours() / 24)
		statusText := fmt.Sprintf("剩余 %d 天", remDays)
		if remDays < 0 {
			statusText = fmt.Sprintf("已过期 %d 天", -remDays)
		} else if remDays == 0 {
			statusText = "今日到期 ⚠️"
		}

		remindInfo := ""
		if t.RemindAt != nil {
			remindInfo = fmt.Sprintf("\n⏰ 提醒: %s", t.RemindAt.Format("2006-01-02 15:04"))
			if t.RemindedAt != nil {
				remindInfo += " (已单次提醒)"
			} else {
				remindInfo += " (待提醒)"
			}
		}

		sb.WriteString(fmt.Sprintf(
			"*%d. %s* [%s]\n📅 到期: %s (%s)%s\n\n",
			i+1, t.Title, t.Category, t.ExpireAt.Format("2006-01-02"), statusText, remindInfo,
		))
	}

	s.telegramService.SendMessageWithKeyboard(user.TelegramBotToken, chatID, sb.String(), GetDefaultTelegramKeyboard())
}

func (s *TelegramBotService) startAddTodoSession(user *model.User, chatID string) {
	GlobalTelegramSession.Set(chatID, &UserSessionState{
		UserID:    user.ID,
		ChatID:    chatID,
		Step:      "WAIT_TODO_TITLE",
		Data:      make(map[string]string),
		ExpiresAt: time.Now().Add(60 * time.Second),
	})

	prompt := "📋 *添加待办事项*\n━━━━━━━━━━━━━━\n请输入待办事项的标题（例如: `阿里云服务器续费`）：\n\n⏱️ *请在 60 秒内回复，超时自动取消*\n（回复 `/cancel` 可随时取消）"
	s.telegramService.SendMessage(user.TelegramBotToken, chatID, prompt)
}

func (s *TelegramBotService) handleStepWaitTodoTitle(user *model.User, chatID, title string, session *UserSessionState) {
	trimmedTitle := strings.TrimSpace(title)
	if trimmedTitle == "" {
		s.telegramService.SendMessage(user.TelegramBotToken, chatID, "❌ 标题不能为空，请重新输入（或输入 /cancel 取消）：")
		return
	}

	session.Data["title"] = trimmedTitle
	session.Step = "WAIT_TODO_DATE"
	session.ExpiresAt = time.Now().Add(60 * time.Second)
	GlobalTelegramSession.Set(chatID, session)

	prompt := fmt.Sprintf(
		"📝 标题已记录: *%s*\n━━━━━━━━━━━━━━\n📅 请输入*到期时间*：\n• 输入天数，如 `7`（表示 7 天后到期）\n• 或输入日期，如 `2026-12-31`\n• 直接回复 `0` 默认 7 天后到期\n\n⏱️ *请在 60 秒内回复，超时自动取消*",
		trimmedTitle,
	)
	s.telegramService.SendMessage(user.TelegramBotToken, chatID, prompt)
}

func (s *TelegramBotService) handleStepWaitTodoDate(user *model.User, chatID, dateInput string, session *UserSessionState) {
	title := session.Data["title"]
	GlobalTelegramSession.Clear(chatID)

	expireAt := parseExpireDate(dateInput)

	todo, err := s.todoService.Create(user.ID, &CreateTodoRequest{
		Title:        title,
		Category:     "TelegramBot",
		ExpireAt:     expireAt,
		ReminderDays: 3,
		RemindAt:     &expireAt,
	})
	if err != nil {
		s.telegramService.SendMessageWithKeyboard(
			user.TelegramBotToken,
			chatID,
			"❌ 创建待办失败: "+err.Error(),
			GetDefaultTelegramKeyboard(),
		)
		return
	}

	remDays := int(todo.ExpireAt.Sub(time.Now()).Hours() / 24)
	successMsg := fmt.Sprintf(
		"✅ *待办事项创建成功！*\n━━━━━━━━━━━━━━\n*事项*: %s\n*到期日期*: %s (剩余 %d 天)\n*分类*: %s\n*提前提醒*: 提前 %d 天自动发送 Telegram 通知",
		todo.Title,
		todo.ExpireAt.Format("2006-01-02"),
		remDays,
		todo.Category,
		todo.ReminderDays,
	)
	s.telegramService.SendMessageWithKeyboard(user.TelegramBotToken, chatID, successMsg, GetDefaultTelegramKeyboard())
}

func (s *TelegramBotService) handleQuickAddTodo(user *model.User, chatID, arg string) {
	parts := strings.SplitN(arg, " ", 2)
	title := strings.TrimSpace(parts[0])
	expireAt := time.Now().AddDate(0, 0, 7)
	if len(parts) > 1 {
		expireAt = parseExpireDate(parts[1])
	}

	todo, err := s.todoService.Create(user.ID, &CreateTodoRequest{
		Title:        title,
		Category:     "TelegramBot",
		ExpireAt:     expireAt,
		ReminderDays: 3,
		RemindAt:     &expireAt,
	})
	if err != nil {
		s.telegramService.SendMessageWithKeyboard(
			user.TelegramBotToken,
			chatID,
			"❌ 创建待办失败: "+err.Error(),
			GetDefaultTelegramKeyboard(),
		)
		return
	}

	remDays := int(todo.ExpireAt.Sub(time.Now()).Hours() / 24)
	successMsg := fmt.Sprintf(
		"✅ *待办事项创建成功！*\n━━━━━━━━━━━━━━\n*事项*: %s\n*到期日期*: %s (剩余 %d 天)\n*提前提醒*: 提前 %d 天自动发送 Telegram 通知",
		todo.Title,
		todo.ExpireAt.Format("2006-01-02"),
		remDays,
		todo.ReminderDays,
	)
	s.telegramService.SendMessageWithKeyboard(user.TelegramBotToken, chatID, successMsg, GetDefaultTelegramKeyboard())
}

func parseExpireDate(input string) time.Time {
	in := strings.TrimSpace(input)
	if in == "" || in == "0" || in == "默认" {
		return time.Now().AddDate(0, 0, 7)
	}

	// Try number of days
	if days, err := strconv.Atoi(in); err == nil && days > 0 {
		return time.Now().AddDate(0, 0, days)
	}

	// Try standard date formats
	formats := []string{
		"2006-01-02",
		"2006/01/02",
		"2006.01.02",
		"2006-01-02 15:04",
		"2006-01-02 15:04:05",
	}
	for _, f := range formats {
		if t, err := time.ParseInLocation(f, in, time.Local); err == nil {
			return t
		}
	}

	// Default fallback
	return time.Now().AddDate(0, 0, 7)
}
