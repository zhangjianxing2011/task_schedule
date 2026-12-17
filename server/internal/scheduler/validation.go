package scheduler

import (
	"time"

	"task-schedule-server/internal/cronutil"
)

var AllowedCronCharRegex = cronutil.AllowedCronCharRegex

const MinimumInterval = cronutil.MinimumInterval

type ParsedCron = cronutil.ParsedCron

func ValidateCronExpression(rawSpec string) (*ParsedCron, error) {
	return cronutil.ValidateCronExpression(rawSpec)
}

func ValidateCronWithMinInterval(rawSpec string, minInterval time.Duration) (*ParsedCron, error) {
	return cronutil.ValidateCronWithMinInterval(rawSpec, minInterval)
}
