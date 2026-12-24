package service

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"task-schedule-server/internal/cronutil"
	"task-schedule-server/internal/model"

	"golang.org/x/net/idna"
	"gorm.io/gorm"
)

const (
	defaultApiMonitorTimeoutSeconds = 60
	maxApiMonitorTimeoutSeconds     = 180
)

func normalizeApiMonitorTimeout(timeoutSeconds int) int {
	if timeoutSeconds <= 0 {
		return defaultApiMonitorTimeoutSeconds
	}
	if timeoutSeconds > maxApiMonitorTimeoutSeconds {
		return maxApiMonitorTimeoutSeconds
	}
	return timeoutSeconds
}

type ApiMonitorService struct {
	db              *gorm.DB
	telegramService *TelegramService
	client          *http.Client
}

func NewApiMonitorService(db *gorm.DB, telegramService *TelegramService) *ApiMonitorService {
	transport := &http.Transport{
		TLSClientConfig:     &tls.Config{InsecureSkipVerify: true},
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
	}
	return &ApiMonitorService{
		db:              db,
		telegramService: telegramService,
		client: &http.Client{
			Transport: transport,
		},
	}
}

type CreateApiMonitorRequest struct {
	Name            string `json:"name" binding:"required,min=1,max=100"`
	URL             string `json:"url"`
	Method          string `json:"method"`
	Headers         string `json:"headers"`
	Body            string `json:"body"`
	TimeoutSeconds  int    `json:"timeoutSeconds"`
	ExpectedStatus  int    `json:"expectedStatus"`
	AssertType      string `json:"assertType"`
	AssertTarget    string `json:"assertTarget"`
	IntervalMinutes int    `json:"intervalMinutes"`
	CronSpec        string `json:"cronSpec"`
	UseCron         bool   `json:"useCron"`
	Enabled         *bool  `json:"enabled"`
}

type UpdateApiMonitorRequest struct {
	Name            *string `json:"name"`
	URL             *string `json:"url"`
	Method          *string `json:"method"`
	Headers         *string `json:"headers"`
	Body            *string `json:"body"`
	TimeoutSeconds  *int    `json:"timeoutSeconds"`
	ExpectedStatus  *int    `json:"expectedStatus"`
	AssertType      *string `json:"assertType"`
	AssertTarget    *string `json:"assertTarget"`
	IntervalMinutes *int    `json:"intervalMinutes"`
	CronSpec        *string `json:"cronSpec"`
	UseCron         *bool   `json:"useCron"`
	Enabled         *bool   `json:"enabled"`
}

type CheckResult struct {
	Success      bool              `json:"success"`
	StatusCode   int               `json:"statusCode"`
	LatencyMs    int64             `json:"latencyMs"`
	ResponseText string            `json:"responseText"`
	Headers      map[string]string `json:"headers"`
	ErrorMsg     string            `json:"errorMsg"`
	CheckTime    time.Time         `json:"checkTime"`
}

func parseTimeParam(s string, isEnd bool) (time.Time, bool) {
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

func (s *ApiMonitorService) List(userID uint, keyword, status, startTime, endTime, timeField string) ([]model.ApiMonitor, error) {
	var list []model.ApiMonitor
	query := s.db.Where("user_id = ?", userID)
	if keyword != "" {
		query = query.Where("(name LIKE ? OR url LIKE ?)", "%"+keyword+"%", "%"+keyword+"%")
	}

	switch status {
	case "healthy":
		query = query.Where("last_status = ? AND enabled = ?", "healthy", true)
	case "failed":
		query = query.Where("last_status = ? AND enabled = ?", "failed", true)
	case "pending":
		query = query.Where("last_status = ? AND enabled = ?", "pending", true)
	case "disabled":
		query = query.Where("enabled = ?", false)
	case "enabled":
		query = query.Where("enabled = ?", true)
	}

	dateCol := "last_check_at"
	if timeField == "createdAt" {
		dateCol = "created_at"
	}

	if tStart, ok := parseTimeParam(startTime, false); ok {
		query = query.Where(dateCol+" >= ?", tStart)
	}
	if tEnd, ok := parseTimeParam(endTime, true); ok {
		query = query.Where(dateCol+" <= ?", tEnd)
	}

	err := query.Order("id DESC").Find(&list).Error
	return list, err
}

func (s *ApiMonitorService) Get(userID, id uint) (*model.ApiMonitor, error) {
	var monitor model.ApiMonitor
	err := s.db.Where("id = ? AND user_id = ?", id, userID).First(&monitor).Error
	if err != nil {
		return nil, errors.New("接口监控任务不存在")
	}
	return &monitor, nil
}

var ErrMonitorURL = errors.New("目标 URL 无效，请输入 HTTP 或 HTTPS 地址，例如 https://api.example.com/health")

// Allow common clipboard formats without rewriting signed query strings.
var pastedHTTPScheme = regexp.MustCompile(`(?i)^(https?)\\?[:：]\\?/\\?/`)

func normalizeMonitorURL(raw string) (string, error) {
	target := strings.TrimFunc(raw, func(r rune) bool {
		return unicode.IsSpace(r) || r == '\uFEFF' || r == '\u200B'
	})
	// Chat clients sometimes copy a visible URL as [URL](URL). Never follow
	// a destination different from the address the user saw.
	if strings.HasPrefix(target, "[") && strings.HasSuffix(target, ")") {
		if label, dest, ok := strings.Cut(target[1:len(target)-1], "]("); ok {
			if label != dest {
				return "", ErrMonitorURL
			}
			target = dest
		}
	}
	target = pastedHTTPScheme.ReplaceAllString(target, "${1}://")
	if strings.Contains(target, "\\") || strings.IndexFunc(target, unicode.IsControl) >= 0 {
		return "", ErrMonitorURL
	}
	authority, _, _ := strings.Cut(target, "/")
	bare := false
	switch {
	case strings.HasPrefix(target, "//"):
		target = "https:" + target
	case strings.EqualFold(authority, "http:") || strings.EqualFold(authority, "https:"):
		// Preserve an explicit scheme, including HTTP for non-TLS endpoints.
	default:
		bare = true
		target = "https://" + target
	}
	u, err := url.Parse(target)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || strings.HasSuffix(u.Host, ":") {
		return "", ErrMonitorURL
	}
	if net.ParseIP(u.Hostname()) == nil {
		host, err := idna.Lookup.ToASCII(u.Hostname())
		if err != nil || strings.HasPrefix(host, ".") || strings.Contains(host, "..") || (bare && !strings.Contains(host, ".")) {
			return "", ErrMonitorURL
		}
	}
	if port := u.Port(); port != "" {
		if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
			return "", ErrMonitorURL
		}
	}
	u.RawQuery = strings.ReplaceAll(u.RawQuery, " ", "%20")
	return u.String(), nil
}

func (s *ApiMonitorService) Create(userID uint, req *CreateApiMonitorRequest) (*model.ApiMonitor, error) {
	target, err := normalizeMonitorURL(req.URL)
	if err != nil {
		return nil, err
	}
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = "GET"
	}

	timeout := normalizeApiMonitorTimeout(req.TimeoutSeconds)

	interval := req.IntervalMinutes
	if interval <= 0 {
		interval = 10
	}

	assertType := strings.TrimSpace(req.AssertType)
	if assertType == "" {
		assertType = "contains"
	}

	expectedStatus := req.ExpectedStatus
	if expectedStatus <= 0 {
		expectedStatus = 200
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	var cronSpec string
	var nextCheckAt *time.Time
	useCron := req.UseCron

	if useCron {
		spec := strings.TrimSpace(req.CronSpec)
		if spec == "" {
			return nil, errors.New("启用 Cron 表达式调度时，Cron 表达式不能为空")
		}
		parsed, err := cronutil.ValidateCronWithMinInterval(spec, 1*time.Minute)
		if err != nil {
			return nil, fmt.Errorf("Cron 表达式校验失败: %v", err)
		}
		cronSpec = parsed.DisplaySpec
		next := parsed.Schedule.Next(time.Now())
		nextCheckAt = &next
	} else {
		next := time.Now().Add(time.Duration(interval) * time.Minute)
		nextCheckAt = &next
	}

	monitor := model.ApiMonitor{
		UserID:          userID,
		Name:            req.Name,
		URL:             target,
		Method:          method,
		Headers:         req.Headers,
		Body:            req.Body,
		TimeoutSeconds:  timeout,
		ExpectedStatus:  expectedStatus,
		AssertType:      assertType,
		AssertTarget:    req.AssertTarget,
		IntervalMinutes: interval,
		CronSpec:        cronSpec,
		UseCron:         useCron,
		NextCheckAt:     nextCheckAt,
		Enabled:         enabled,
		LastStatus:      "pending",
	}

	if err := s.db.Create(&monitor).Error; err != nil {
		return nil, err
	}

	// Trigger initial check asynchronously
	go func(m model.ApiMonitor) {
		_, _ = s.PerformCheckAndNotify(&m)
	}(monitor)

	return &monitor, nil
}

func (s *ApiMonitorService) Update(userID, id uint, req *UpdateApiMonitorRequest) (*model.ApiMonitor, error) {
	monitor, err := s.Get(userID, id)
	if err != nil {
		return nil, err
	}

	updates := map[string]interface{}{}
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.URL != nil {
		target, err := normalizeMonitorURL(*req.URL)
		if err != nil {
			return nil, err
		}
		updates["url"] = target
	}
	if req.Method != nil {
		updates["method"] = strings.ToUpper(strings.TrimSpace(*req.Method))
	}
	if req.Headers != nil {
		updates["headers"] = *req.Headers
	}
	if req.Body != nil {
		updates["body"] = *req.Body
	}
	if req.TimeoutSeconds != nil {
		to := normalizeApiMonitorTimeout(*req.TimeoutSeconds)
		updates["timeout_seconds"] = to
	}
	if req.ExpectedStatus != nil {
		updates["expected_status"] = *req.ExpectedStatus
	}
	if req.AssertType != nil {
		updates["assert_type"] = *req.AssertType
	}
	if req.AssertTarget != nil {
		updates["assert_target"] = *req.AssertTarget
	}
	if req.IntervalMinutes != nil {
		intv := *req.IntervalMinutes
		if intv <= 0 {
			intv = 10
		}
		updates["interval_minutes"] = intv
	}
	if req.Enabled != nil {
		updates["enabled"] = *req.Enabled
	}

	targetUseCron := monitor.UseCron
	if req.UseCron != nil {
		targetUseCron = *req.UseCron
		updates["use_cron"] = targetUseCron
	}

	if targetUseCron {
		targetCronSpec := monitor.CronSpec
		if req.CronSpec != nil {
			targetCronSpec = strings.TrimSpace(*req.CronSpec)
		}
		if targetCronSpec == "" {
			return nil, errors.New("启用 Cron 表达式调度时，Cron 表达式不能为空")
		}
		parsed, err := cronutil.ValidateCronWithMinInterval(targetCronSpec, 1*time.Minute)
		if err != nil {
			return nil, fmt.Errorf("Cron 表达式校验失败: %v", err)
		}
		updates["cron_spec"] = parsed.DisplaySpec
		next := parsed.Schedule.Next(time.Now())
		updates["next_check_at"] = next
	} else {
		if req.CronSpec != nil {
			updates["cron_spec"] = *req.CronSpec
		}
		intv := monitor.IntervalMinutes
		if req.IntervalMinutes != nil {
			intv = *req.IntervalMinutes
			if intv <= 0 {
				intv = 10
			}
		}
		next := time.Now().Add(time.Duration(intv) * time.Minute)
		updates["next_check_at"] = next
	}

	if len(updates) > 0 {
		if err := s.db.Model(monitor).Updates(updates).Error; err != nil {
			return nil, err
		}
	}

	return s.Get(userID, id)
}

func (s *ApiMonitorService) Delete(userID, id uint) error {
	res := s.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.ApiMonitor{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("任务不存在或无权操作")
	}
	return nil
}

// ExecuteCheck performs the HTTP request and runs assertions
func (s *ApiMonitorService) ExecuteCheck(
	method, targetURL, headersStr, bodyStr string,
	timeoutSec, expectedStatus int,
	assertType, assertTarget string,
) *CheckResult {
	now := time.Now()
	res := &CheckResult{
		CheckTime: now,
		Headers:   make(map[string]string),
	}

	timeoutSec = normalizeApiMonitorTimeout(timeoutSec)

	// 1. Prepare context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSec)*time.Second)
	defer cancel()

	// 2. Prepare Request
	var bodyReader io.Reader
	if bodyStr != "" && method != "GET" && method != "HEAD" {
		bodyReader = bytes.NewBufferString(bodyStr)
	}

	httpReq, err := http.NewRequestWithContext(ctx, method, targetURL, bodyReader)
	if err != nil {
		res.Success = false
		res.ErrorMsg = fmt.Sprintf("构建请求失败: %v", err)
		return res
	}

	// Default User-Agent
	httpReq.Header.Set("User-Agent", "TaskSchedule-ApiMonitor/1.0")

	// Parse custom headers (support JSON object or key:value lines)
	if headersStr != "" {
		var headerMap map[string]string
		if err := json.Unmarshal([]byte(headersStr), &headerMap); err == nil {
			for k, v := range headerMap {
				httpReq.Header.Set(k, v)
			}
		} else {
			lines := strings.Split(headersStr, "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if idx := strings.Index(line, ":"); idx > 0 {
					k := strings.TrimSpace(line[:idx])
					v := strings.TrimSpace(line[idx+1:])
					httpReq.Header.Set(k, v)
				}
			}
		}
	}

	// If body is JSON and Content-Type not set, auto add Content-Type
	if bodyStr != "" && httpReq.Header.Get("Content-Type") == "" {
		if strings.HasPrefix(strings.TrimSpace(bodyStr), "{") || strings.HasPrefix(strings.TrimSpace(bodyStr), "[") {
			httpReq.Header.Set("Content-Type", "application/json")
		}
	}

	// 3. Send Request & measure latency
	startTime := time.Now()
	resp, err := s.client.Do(httpReq)
	latency := time.Since(startTime).Milliseconds()
	res.LatencyMs = latency

	if err != nil {
		res.Success = false
		res.ErrorMsg = fmt.Sprintf("网络请求失败: %v", err)
		return res
	}
	defer resp.Body.Close()

	res.StatusCode = resp.StatusCode
	for k, v := range resp.Header {
		if len(v) > 0 {
			res.Headers[k] = v[0]
		}
	}

	// Read response body (up to 512 KB)
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		res.Success = false
		res.ErrorMsg = fmt.Sprintf("读取响应体失败: %v", err)
		return res
	}
	respBodyStr := string(bodyBytes)

	// Save snippet for display (up to 1500 chars)
	if len(respBodyStr) > 1500 {
		res.ResponseText = respBodyStr[:1500] + "\n...(响应内容已截断)..."
	} else {
		res.ResponseText = respBodyStr
	}

	// 4. Assert Expected Status Code
	if expectedStatus > 0 && resp.StatusCode != expectedStatus {
		res.Success = false
		res.ErrorMsg = fmt.Sprintf("状态码不符合预期: 期望 %d，实际返回 %d", expectedStatus, resp.StatusCode)
		return res
	}

	// 5. Assert Response Body Content / Parameters
	target := strings.TrimSpace(assertTarget)
	if target != "" {
		switch assertType {
		case "contains":
			if !strings.Contains(respBodyStr, target) {
				res.Success = false
				res.ErrorMsg = fmt.Sprintf("响应未包含期望参数/文本: %q", target)
				return res
			}
		case "not_contains":
			if strings.Contains(respBodyStr, target) {
				res.Success = false
				res.ErrorMsg = fmt.Sprintf("响应中包含了禁止出现的异常信息: %q", target)
				return res
			}
		case "json_path":
			if err := assertJsonPath(respBodyStr, target); err != nil {
				res.Success = false
				res.ErrorMsg = err.Error()
				return res
			}
		case "regex":
			re, err := regexp.Compile(target)
			if err != nil {
				res.Success = false
				res.ErrorMsg = fmt.Sprintf("正则表达式无效: %v", err)
				return res
			}
			if !re.MatchString(respBodyStr) {
				res.Success = false
				res.ErrorMsg = fmt.Sprintf("响应内容未匹配正则表达式: %s", target)
				return res
			}
		default:
			// Fallback to contains
			if !strings.Contains(respBodyStr, target) {
				res.Success = false
				res.ErrorMsg = fmt.Sprintf("响应未包含期望参数/文本: %q", target)
				return res
			}
		}
	}

	res.Success = true
	return res
}

// assertJsonPath checks nested JSON key=val or key presence
func assertJsonPath(jsonStr, target string) error {
	var data interface{}
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		return fmt.Errorf("响应不是合法的 JSON 格式: %w", err)
	}

	// Target format: "key=expected" or "a.b.c=expected" or "key"
	parts := strings.SplitN(target, "=", 2)
	path := strings.TrimSpace(parts[0])
	hasExpected := len(parts) == 2
	expectedVal := ""
	if hasExpected {
		expectedVal = strings.TrimSpace(parts[1])
	}

	keys := strings.Split(path, ".")
	curr := data
	for _, k := range keys {
		m, ok := curr.(map[string]interface{})
		if !ok {
			return fmt.Errorf("JSON 路径 %q 不存在", path)
		}
		val, exists := m[k]
		if !exists {
			return fmt.Errorf("JSON 字段 %q 不存在", path)
		}
		curr = val
	}

	if hasExpected {
		actualStr := fmt.Sprintf("%v", curr)
		if actualStr != expectedVal {
			return fmt.Errorf("JSON 字段 %q 的值 %q 与预期 %q 不匹配", path, actualStr, expectedVal)
		}
	}
	return nil
}

// PerformCheckAndNotify executes the check, persists stats, and pushes alert ONLY on failure
func (s *ApiMonitorService) PerformCheckAndNotify(m *model.ApiMonitor) (*CheckResult, error) {
	result := s.ExecuteCheck(
		m.Method, m.URL, m.Headers, m.Body,
		m.TimeoutSeconds, m.ExpectedStatus,
		m.AssertType, m.AssertTarget,
	)

	now := time.Now()
	updates := map[string]interface{}{
		"last_check_at":   now,
		"last_latency_ms": result.LatencyMs,
		"last_response":   result.ResponseText,
	}

	// Calculate and update next_check_at
	if m.UseCron && m.CronSpec != "" {
		if parsed, err := cronutil.ValidateCronWithMinInterval(m.CronSpec, 1*time.Minute); err == nil {
			next := parsed.Schedule.Next(now)
			updates["next_check_at"] = next
		}
	} else {
		interval := m.IntervalMinutes
		if interval <= 0 {
			interval = 10
		}
		updates["next_check_at"] = now.Add(time.Duration(interval) * time.Minute)
	}

	if result.Success {
		updates["last_status"] = "healthy"
		updates["last_error"] = ""
		updates["fail_count"] = 0
		log.Printf("[ApiMonitor] 接口检测成功: [%s] %s %s (%dms)", m.Name, m.Method, m.URL, result.LatencyMs)
		// 成功不需要推送
	} else {
		updates["last_status"] = "failed"
		updates["last_error"] = result.ErrorMsg
		updates["fail_count"] = m.FailCount + 1
		log.Printf("[ApiMonitor] 接口检测失败: [%s] %s %s -> %s", m.Name, m.Method, m.URL, result.ErrorMsg)

		// 失败后推送 Telegram 消息
		go s.sendFailureNotification(m, result, m.FailCount+1)
	}

	if err := s.db.Model(m).Updates(updates).Error; err != nil {
		log.Printf("[ApiMonitor] 更新检测状态失败: %v", err)
	}

	return result, nil
}

func (s *ApiMonitorService) Check(userID, id uint) (*CheckResult, error) {
	monitor, err := s.Get(userID, id)
	if err != nil {
		return nil, err
	}
	return s.PerformCheckAndNotify(monitor)
}

func (s *ApiMonitorService) TestDirect(req *CreateApiMonitorRequest) (*CheckResult, error) {
	target, err := normalizeMonitorURL(req.URL)
	if err != nil {
		return nil, err
	}
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = "GET"
	}
	timeout := normalizeApiMonitorTimeout(req.TimeoutSeconds)
	expectedStatus := req.ExpectedStatus
	if expectedStatus <= 0 {
		expectedStatus = 200
	}
	assertType := req.AssertType
	if assertType == "" {
		assertType = "contains"
	}
	return s.ExecuteCheck(method, target, req.Headers, req.Body, timeout, expectedStatus, assertType, req.AssertTarget), nil
}

// sendFailureNotification sends a Telegram alert and records the log
func (s *ApiMonitorService) sendFailureNotification(m *model.ApiMonitor, res *CheckResult, failCount int) {
	var user model.User
	if err := s.db.First(&user, m.UserID).Error; err != nil {
		return
	}

	if user.TelegramBotToken == "" || user.TelegramChatID == "" {
		return
	}

	scheduleDesc := fmt.Sprintf("每 %d 分钟", m.IntervalMinutes)
	if m.UseCron && m.CronSpec != "" {
		scheduleDesc = fmt.Sprintf("Cron (%s)", m.CronSpec)
	}

	msg := fmt.Sprintf(
		"🚨 *【接口检测告警】请求失败*\n"+
			"━━━━━━━━━━━━━━\n"+
			"📌 *监控名称*: %s\n"+
			"🔗 *请求地址*: `%s`\n"+
			"📡 *请求方法*: `%s`\n"+
			"⏱️ *调度规则*: %s\n"+
			"⚡ *响应耗时*: %d ms\n"+
			"❌ *失败原因*: %s\n"+
			"⚠️ *连续失败*: %d 次\n"+
			"📅 *检测时间*: %s\n"+
			"━━━━━━━━━━━━━━\n"+
			"请及时检查目标服务是否正常运行！",
		m.Name,
		m.URL,
		m.Method,
		scheduleDesc,
		res.LatencyMs,
		res.ErrorMsg,
		failCount,
		time.Now().Format("2006-01-02 15:04:05"),
	)

	err := s.telegramService.SendMessage(user.TelegramBotToken, user.TelegramChatID, msg)
	if err != nil {
		log.Printf("[ApiMonitor] 发送告警通知到 Telegram 失败: %v", err)
	} else {
		log.Printf("[ApiMonitor] 已成功发送告警通知到 Telegram: [%s]", m.Name)
	}

	// Record to NotificationLog
	logItem := model.NotificationLog{
		UserID:     m.UserID,
		Type:       "api_monitor",
		TargetID:   m.ID,
		TargetName: m.Name,
		Message:    msg,
		Success:    err == nil,
		ErrorMsg:   res.ErrorMsg,
		SentAt:     time.Now(),
	}
	s.db.Create(&logItem)
}

// RunDueChecks runs all enabled monitors that are due for check
func (s *ApiMonitorService) RunDueChecks() {
	var monitors []model.ApiMonitor
	if err := s.db.Where("enabled = ?", true).Find(&monitors).Error; err != nil {
		log.Printf("[ApiMonitor] 查询待检测任务失败: %v", err)
		return
	}

	now := time.Now()
	// Bounded worker pool: limit concurrent checks to 10
	sem := make(chan struct{}, 10)

	for i := range monitors {
		m := monitors[i]
		isDue := false

		if m.UseCron && m.CronSpec != "" {
			if m.LastCheckAt == nil {
				isDue = true
			} else {
				parsed, err := cronutil.ValidateCronWithMinInterval(m.CronSpec, 1*time.Minute)
				if err == nil {
					nextRun := parsed.Schedule.Next(*m.LastCheckAt)
					if now.After(nextRun) || now.Equal(nextRun) {
						isDue = true
					}
				}
			}
		} else {
			interval := m.IntervalMinutes
			if interval <= 0 {
				interval = 10
			}
			if m.LastCheckAt == nil {
				isDue = true
			} else if now.Sub(*m.LastCheckAt) >= time.Duration(interval)*time.Minute {
				isDue = true
			}
		}

		if isDue {
			sem <- struct{}{}
			go func(item model.ApiMonitor) {
				defer func() { <-sem }()
				_, _ = s.PerformCheckAndNotify(&item)
			}(m)
		}
	}
}
