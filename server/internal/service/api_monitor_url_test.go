package service

import "testing"

func TestNormalizeMonitorURL(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"https://wtz9.com/api/captcha/generate", "https://wtz9.com/api/captcha/generate"},
		{"[https://wtz9.com/api/captcha/generate](https://wtz9.com/api/captcha/generate)", "https://wtz9.com/api/captcha/generate"},
		{"\uFEFF https://api.example.org/Check?a=%2F&b=1&b=2\n", "https://api.example.org/Check?a=%2F&b=1&b=2"},
		{"https\\://api.example.org/path", "https://api.example.org/path"},
		{"https：//api.example.org/path", "https://api.example.org/path"},
		{"https:\\/\\/api.example.org/", "https://api.example.org/"},
		{"API.example.org:8443/status?q=a b", "https://API.example.org:8443/status?q=a%20b"},
		{"api.example.org/check?next=https://other.example.org", "https://api.example.org/check?next=https://other.example.org"},
		{"//api.example.org:8443", "https://api.example.org:8443"},
		{"HTTP://api.example.org:80", "http://api.example.org:80"},
		{"https://[2001:db8::1]:8443/", "https://[2001:db8::1]:8443/"},
	} {
		got, err := normalizeMonitorURL(tc.input)
		if err != nil || got != tc.want {
			t.Errorf("%q: got %q, %v; want %q", tc.input, got, err, tc.want)
		}
	}
	for _, input := range []string{"[https://example.org](https://other.example.org)", "", "  ", "http://", "https:///check", "/check", "https://example.org:", "https://api.example.org:99999", "https://api.example.org:0", "https://a b/check", "file:///tmp/file", "ftp://api.example.org/", "mailto:user@example.org", "invalid", "https://api.example.org/\r\nX: a", "https://api.example.org/%zz", "https://user:pass@api.example.org", "https://api.example.org\\path"} {
		if _, err := normalizeMonitorURL(input); err == nil {
			t.Errorf("unexpected acceptance of %q", input)
		}
	}
}
