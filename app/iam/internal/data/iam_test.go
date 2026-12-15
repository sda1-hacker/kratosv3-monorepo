package data

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestFormatDeletedUsername(t *testing.T) {
	got := formatDeletedUsername("zhangsan", 1734250000)
	if got != "zhangsan__del_1734250000" {
		t.Fatalf("unexpected archived username: %q", got)
	}

	// 超长用户名截断保护：确保归档后总长度不超过 VARCHAR(64)
	longName := strings.Repeat("a", 64)
	gotLong := formatDeletedUsername(longName, 1734250000)
	if len(gotLong) > 64 {
		t.Fatalf("expected archived username len <= 64, got %d (%q)", len(gotLong), gotLong)
	}
	if !strings.HasSuffix(gotLong, "__del_1734250000") {
		t.Fatalf("expected __del_ suffix preserved, got %q", gotLong)
	}
}

func TestSeedAdminBcryptHashValid(t *testing.T) {
	// 校验 deploy/sql/002_iam_seed.sql 中预置的 admin 密码哈希确实对应 Admin@123456
	const seedHash = "$2a$10$Wa6WWkUUd9DXeUBK6fhnP.wzVC.BpH2vWqvEVGkJDOpCAJ2Goq9VG"
	if err := bcrypt.CompareHashAndPassword([]byte(seedHash), []byte("Admin@123456")); err != nil {
		t.Fatalf("seed SQL admin bcrypt hash mismatch: %v", err)
	}
}
