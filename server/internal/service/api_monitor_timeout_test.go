package service

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestWhoisRequestTimeout(t *testing.T) {
	if whoisRequestTimeout != 3*time.Minute {
		t.Fatalf("whoisRequestTimeout = %s, want 3m", whoisRequestTimeout)
	}
}

type timeoutCaptureRoundTripper struct {
	deadline time.Time
}

func (t *timeoutCaptureRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	t.deadline, _ = req.Context().Deadline()
	return nil, context.DeadlineExceeded
}

func TestNormalizeApiMonitorTimeout(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   int
		want int
	}{
		{name: "zero uses one minute default", in: 0, want: 60},
		{name: "negative uses one minute default", in: -1, want: 60},
		{name: "custom value is preserved", in: 90, want: 90},
		{name: "three minutes is allowed", in: 180, want: 180},
		{name: "values above three minutes are capped", in: 181, want: 180},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeApiMonitorTimeout(tc.in); got != tc.want {
				t.Fatalf("normalizeApiMonitorTimeout(%d) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestExecuteCheckCapsRequestTimeout(t *testing.T) {
	transport := &timeoutCaptureRoundTripper{}
	svc := &ApiMonitorService{client: &http.Client{Transport: transport}}

	result := svc.ExecuteCheck("GET", "http://example.com", "", "", 10*60, 200, "", "")
	if result.Success {
		t.Fatal("expected the synthetic request to fail")
	}
	if transport.deadline.IsZero() {
		t.Fatal("request did not receive a context deadline")
	}
	remaining := time.Until(transport.deadline)
	if remaining < 179*time.Second || remaining > 180*time.Second {
		t.Fatalf("request timeout remaining = %s, want approximately 180s", remaining)
	}
}
