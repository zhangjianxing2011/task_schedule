package service

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/likexian/whois"
	whoisparser "github.com/likexian/whois-parser"
)

const whoisRequestTimeout = 3 * time.Minute

func CleanDomain(raw string) string {
	d := strings.TrimSpace(raw)
	if strings.Contains(d, "://") {
		u, err := url.Parse(d)
		if err != nil || u.Hostname() == "" {
			return ""
		}
		d = u.Hostname()
	}
	// Strip port if present
	if host, _, err := net.SplitHostPort(d); err == nil {
		d = host
	}
	// Strip trailing slashes or paths
	parts := strings.Split(d, "/")
	d = parts[0]
	d = strings.ToLower(strings.TrimSpace(d))
	if strings.ContainsAny(d, " \t\r\n") {
		return ""
	}
	return d
}

// CheckSSL connects to domain:443 with SNI and returns the certificate expiration date
func CheckSSL(domain string) (*time.Time, error) {
	cleaned := CleanDomain(domain)
	if cleaned == "" {
		return nil, fmt.Errorf("域名不能为空")
	}

	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
	}

	conn, err := tls.DialWithDialer(
		dialer,
		"tcp",
		net.JoinHostPort(cleaned, "443"),
		&tls.Config{
			ServerName:         cleaned,
			InsecureSkipVerify: false,
		},
	)
	if err != nil {
		// A failed validation still exposes the peer expiry, but is not a healthy check.
		var validation *tls.CertificateVerificationError
		if errors.As(err, &validation) && len(validation.UnverifiedCertificates) > 0 {
			expiry := validation.UnverifiedCertificates[0].NotAfter
			return &expiry, fmt.Errorf("证书验证失败: %w", validation.Err)
		}
		return nil, fmt.Errorf("TLS 连接失败: %w", err)
	}
	defer conn.Close()

	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return nil, fmt.Errorf("未获取到证书")
	}

	expireAt := certs[0].NotAfter
	return &expireAt, nil
}

// CheckWhois queries WHOIS data and parses expiration date
func CheckWhois(domain string) (*time.Time, error) {
	cleaned := CleanDomain(domain)
	if cleaned == "" {
		return nil, fmt.Errorf("域名不能为空")
	}

	client := whois.NewClient().SetDialer(&net.Dialer{Timeout: whoisRequestTimeout}).SetTimeout(whoisRequestTimeout)
	raw, err := client.Whois(cleaned)
	if err != nil {
		return nil, fmt.Errorf("WHOIS 查询失败: %w", err)
	}

	result, err := whoisparser.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("WHOIS 解析失败（可能该顶级域名未开放或格式不兼容）: %w", err)
	}

	if result.Domain == nil {
		return nil, fmt.Errorf("WHOIS 未返回域名信息")
	}
	if result.Domain.ExpirationDateInTime != nil {
		return result.Domain.ExpirationDateInTime, nil
	}

	if result.Domain.ExpirationDate != "" {
		formats := []string{
			time.RFC3339,
			"2006-01-02T15:04:05Z",
			"2006-01-02 15:04:05",
			"2006-01-02",
			"02-Jan-2006",
			"2006.01.02",
		}
		for _, f := range formats {
			if t, err := time.Parse(f, strings.TrimSpace(result.Domain.ExpirationDate)); err == nil {
				return &t, nil
			}
		}
	}

	return nil, fmt.Errorf("未能从 WHOIS 信息中提取到期时间")
}

type domainProbe func(string) (*time.Time, error)
type probeResult struct {
	expiry *time.Time
	err    error
}

// Bound the whole inspection, including multi-hop WHOIS lookups. Each worker
// has one buffered result so a late reply cannot block or change stored state.
func runProbes(domain string, budget time.Duration, ssl, whoisProbe domainProbe) (probeResult, probeResult) {
	timer := time.NewTimer(budget)
	defer timer.Stop()
	start := func(check domainProbe) <-chan probeResult {
		done := make(chan probeResult, 1)
		go func() {
			var res probeResult
			defer func() {
				if recover() != nil {
					res.err = errors.New("检测时发生异常")
				}
				done <- res
			}()
			res.expiry, res.err = check(domain)
			if res.expiry == nil && res.err == nil {
				res.err = errors.New("未获取到期时间")
			}
		}()
		return done
	}
	var a, b <-chan probeResult
	if ssl != nil {
		a = start(ssl)
	}
	if whoisProbe != nil {
		b = start(whoisProbe)
	}
	var left, right probeResult
	for a != nil || b != nil {
		select {
		case left = <-a:
			a = nil
		case right = <-b:
			b = nil
		case <-timer.C:
			if a != nil {
				left.err = context.DeadlineExceeded
			}
			if b != nil {
				right.err = context.DeadlineExceeded
			}
			return left, right
		}
	}
	return left, right
}

func probeFailure(err error) string {
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &netErr) && netErr.Timeout() {
		return "检测超时"
	}
	detail := []rune(err.Error())
	if len(detail) > 210 {
		return string(detail[:210]) + "…"
	}
	return string(detail)
}
