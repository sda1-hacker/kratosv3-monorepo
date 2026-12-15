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

	// trust_proxy=true（前置可信 Nginx/Ingress）：信任 X-Forwarded-For 首个真实客户端 IP
	if got := extractClientIP(req, true); got != "1.1.1.1" {
		t.Fatalf("trustProxy=true should return first X-Forwarded-For IP, got %q", got)
	}
}
