package server

import (
	stdhttp "net/http"
	"testing"
)

func TestExtractClientIPAntiSpoofing(t *testing.T) {
	req, _ := stdhttp.NewRequest(stdhttp.MethodPost, "/v1/auth/login", nil)
	req.RemoteAddr = "203.0.113.10:54321"
	req.Header.Set("X-Forwarded-For", "1.1.1.1, 10.0.0.1")
	req.Header.Set("X-Real-IP", "2.2.2.2")

	// 默认 trust_proxy=false：必须忽略客户端伪造的 X-Forwarded-For，直取 RemoteAddr
	if got := extractClientIP(req, false); got != "203.0.113.10" {
		t.Fatalf("trustProxy=false should ignore spoofed headers, got %q", got)
	}

	// trust_proxy=true（前置可信 Nginx/Ingress）：优先信任边缘代理覆写的 X-Real-IP
	if got := extractClientIP(req, true); got != "2.2.2.2" {
		t.Fatalf("trustProxy=true should prefer X-Real-IP, got %q", got)
	}

	// 无 X-Real-IP 时：取 X-Forwarded-For 最右侧由代理追加的真实 IP（防客户端伪造最左侧条目）
	req.Header.Del("X-Real-IP")
	if got := extractClientIP(req, true); got != "10.0.0.1" {
		t.Fatalf("trustProxy=true without X-Real-IP should return rightmost X-Forwarded-For IP, got %q", got)
	}
}
