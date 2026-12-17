package cronutil

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

// AllowedCronCharRegex enforces a strict character whitelist:
// Only digits, spaces, and standard cron operators (* , - /) are allowed.
// This strictly rejects shell metacharacters (; & | $ ` < > ( ) \ " ' etc.) and letters.
var AllowedCronCharRegex = regexp.MustCompile(`^[0-9\s\*\,\-\/]+$`)

// MinimumInterval defines the safety lower bound between task executions.
const MinimumInterval = 30 * time.Minute

// ParsedCron holds the validated results.
type ParsedCron struct {
	NormalizedSpec string // 6-field spec for robfig/cron/v3 (with seconds)
	DisplaySpec    string // 5-field standard cron for user display
	Schedule       cron.Schedule
	NextRunTimes   []time.Time
}

// ValidateCronExpression thoroughly checks and normalizes a cron expression with 30-min minimum interval.
func ValidateCronExpression(rawSpec string) (*ParsedCron, error) {
	return ValidateCronWithMinInterval(rawSpec, MinimumInterval)
}

// ValidateCronWithMinInterval allows custom safety lower bound (e.g. 1 minute for API monitors).
func ValidateCronWithMinInterval(rawSpec string, minInterval time.Duration) (*ParsedCron, error) {
	spec := strings.TrimSpace(rawSpec)
	if spec == "" {
		return nil, fmt.Errorf("Cron 表达式不能为空")
	}

	// 1. Length constraint (prevent buffer exhaustion)
	if len(spec) > 64 {
		return nil, fmt.Errorf("Cron 表达式长度过长，不得超过 64 个字符")
	}

	// 2. Character whitelist validation (anti-injection)
	if !AllowedCronCharRegex.MatchString(spec) {
		return nil, fmt.Errorf("Cron 表达式包含非法字符！为防止命令注入，仅允许数字、空格及 *, -, /, , 符号")
	}

	// 3. Field count validation & normalization
	fields := strings.Fields(spec)
	var normalizedSpec string
	var displaySpec string

	switch len(fields) {
	case 5:
		// Standard 5-field unix cron (minute, hour, dom, month, dow)
		// Prepend 0 for robfig/cron/v3 with seconds
		normalizedSpec = "0 " + spec
		displaySpec = spec
	case 6:
		// 6-field cron with seconds
		// Strictly enforce seconds == "0" to prevent high-frequency second-level scheduling
		if fields[0] != "0" {
			return nil, fmt.Errorf("为保障系统稳定性，秒字段仅允许固定为 0 (禁止高频秒级调度)")
		}
		normalizedSpec = spec
		displaySpec = strings.Join(fields[1:], " ")
	default:
		return nil, fmt.Errorf("Cron 表达式字段数量错误 (必须为 5 个标准字段: 分 时 日 月 周，当前为 %d 个)", len(fields))
	}

	// 4. Robfig cron parser syntax validation
	parser := cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
	schedule, err := parser.Parse(normalizedSpec)
	if err != nil {
		return nil, fmt.Errorf("Cron 表达式语法解析失败: %w", err)
	}

	// 5. Anti-DoS frequency check (verify interval >= minInterval)
	if minInterval <= 0 {
		minInterval = 1 * time.Minute
	}

	now := time.Now()
	t1 := schedule.Next(now)
	t2 := schedule.Next(t1)
	t3 := schedule.Next(t2)

	if t2.IsZero() || t1.IsZero() {
		return nil, fmt.Errorf("Cron 表达式无法计算下一次触发时间")
	}

	interval1 := t2.Sub(t1)
	if interval1 < minInterval {
		return nil, fmt.Errorf("定时任务执行频率过高 (检测到间隔仅为 %v)！最小执行间隔不得低于 %v", interval1.Round(time.Minute), minInterval)
	}

	if !t3.IsZero() {
		interval2 := t3.Sub(t2)
		if interval2 < minInterval {
			return nil, fmt.Errorf("定时任务执行频率过高 (检测到间隔仅为 %v)！最小执行间隔不得低于 %v", interval2.Round(time.Minute), minInterval)
		}
	}

	return &ParsedCron{
		NormalizedSpec: normalizedSpec,
		DisplaySpec:    displaySpec,
		Schedule:       schedule,
		NextRunTimes:   []time.Time{t1, t2, t3},
	}, nil
}
