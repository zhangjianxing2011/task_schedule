package service

import (
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"task-schedule-server/internal/model"
)

const attemptsPerMinute = 5
const failuresPerLock = 5

var ErrCredentials = errors.New("用户名或密码错误")

type LoginLimit struct {
	Seconds string
	Account bool
}

func (l *LoginLimit) Error() string {
	if l.Account {
		seconds, _ := new(big.Int).SetString(l.Seconds, 10)
		if seconds != nil && seconds.Cmp(big.NewInt(60)) >= 0 {
			minutes := new(big.Int).Quo(seconds.Add(seconds, big.NewInt(59)), big.NewInt(60))
			return fmt.Sprintf("账号已暂停登录，请在 %s 分钟后重试", minutes)
		}
		return fmt.Sprintf("账号已暂停登录，请在 %s 秒后重试", l.Seconds)
	}
	return fmt.Sprintf("每分钟最多登录 5 次，请在 %s 秒后重试", l.Seconds)
}

// Keep only accepted attempts from the last minute. A rejected request never
// extends the window. Sweep stale keys even if their clients never return.
type loginWindow struct {
	mu      sync.Mutex
	hits    map[string][]time.Time
	sweepAt time.Time
}

func (w *loginWindow) take(key string, now time.Time) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.hits == nil {
		w.hits = make(map[string][]time.Time)
	}
	cutoff := now.Add(-time.Minute)
	if !now.Before(w.sweepAt) {
		for k, ts := range w.hits {
			if !ts[len(ts)-1].After(cutoff) {
				delete(w.hits, k)
			}
		}
		w.sweepAt = now.Add(time.Minute)
	}
	ts := w.hits[key]
	for len(ts) > 0 && !ts[0].After(cutoff) {
		ts = ts[1:]
	}
	if len(ts) >= attemptsPerMinute {
		return int((ts[0].Sub(cutoff) + time.Second - 1) / time.Second)
	}
	w.hits[key] = append(ts, now)
	return 0
}

func (s *AuthService) LimitLogin(ip string) *LoginLimit {
	if retry := s.attempts.take("ip:"+ip, s.now()); retry > 0 {
		return &LoginLimit{Seconds: strconv.Itoa(retry)}
	}
	return nil
}

func positiveDecimal(raw string) (*big.Int, error) {
	n, ok := new(big.Int).SetString(raw, 10)
	if !ok || n.Sign() <= 0 {
		return nil, errors.New("invalid stored login lock")
	}
	return n, nil
}

func advanceLock(state *model.LoginLock, now time.Time) error {
	// The first pair 15,15 seeds the next lock at 30, then 45,75,...
	minutes := big.NewInt(15)
	if state.Minutes == "" {
		state.PreviousMinutes = "15"
	} else {
		prev, err := positiveDecimal(state.PreviousMinutes)
		if err != nil {
			return err
		}
		last, err := positiveDecimal(state.Minutes)
		if err != nil {
			return err
		}
		minutes.Add(prev, last)
		state.PreviousMinutes = state.Minutes
	}
	state.Minutes = minutes.String()
	span := new(big.Int).Mul(minutes, big.NewInt(60000))
	state.UntilMillis = span.Add(span, big.NewInt(now.UnixMilli())).String()
	state.Failures = 0
	return nil
}

func remainingLock(state *model.LoginLock, now time.Time) (string, error) {
	if state.UntilMillis == "" {
		return "", nil
	}
	ms, err := positiveDecimal(state.UntilMillis)
	if err != nil {
		return "", err
	}
	ms.Sub(ms, big.NewInt(now.UnixMilli()))
	if ms.Sign() <= 0 {
		return "", nil
	}
	ms.Add(ms, big.NewInt(999))
	return ms.Quo(ms, big.NewInt(1000)).String(), nil
}

// Both web login and Telegram binding use this single service instance.
// Serializing by user ID keeps concurrent attempts ordered without holding a
// SQLite write transaction during password verification.
func (s *AuthService) checkPassword(username, password string) (*model.User, error) {
	var user model.User
	err := s.db.Where("username = ?", username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrCredentials
	}
	if err != nil {
		return nil, err
	}
	mu := &s.accountLocks[user.ID%uint(len(s.accountLocks))]
	mu.Lock()
	defer mu.Unlock()

	state := model.LoginLock{UserID: user.ID}
	err = s.db.First(&state).Error
	exists := err == nil
	if !exists && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if wait, err := remainingLock(&state, s.now()); err != nil {
		return nil, err
	} else if wait != "" {
		return nil, &LoginLimit{Seconds: wait, Account: true}
	}

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) == nil {
		if exists {
			if err := s.db.Delete(&state).Error; err != nil {
				return nil, err
			}
		}
		return &user, nil
	}
	state.Failures++
	now := s.now()
	locked := state.Failures >= failuresPerLock
	if locked {
		if err := advanceLock(&state, now); err != nil {
			return nil, err
		}
	}
	if err := s.db.Save(&state).Error; err != nil {
		return nil, err
	}
	if locked {
		wait, err := remainingLock(&state, now)
		if err != nil {
			return nil, err
		}
		return nil, &LoginLimit{Seconds: wait, Account: true}
	}
	return nil, ErrCredentials
}
