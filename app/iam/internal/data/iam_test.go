package data

import (
	"strings"
	"testing"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

func TestFormatDeletedUsername(t *testing.T) {
	got := formatDeletedUsername("zhangsan", 42, 1734250000)
	if got != "zhangsan__del_42_1734250000" {
		t.Fatalf("unexpected archived username: %q", got)
	}

	// 超长用户名（含中文 UTF-8 多字节字符）字节截断保护：确保归档后 UTF-8 字节数 <= 64（对齐 Ent MaxLen）且 UTF-8 合法
	longName := strings.Repeat("张", 64)
	gotLong := formatDeletedUsername(longName, 999, 1734250000)
	if len(gotLong) > 64 {
		t.Fatalf("expected archived username bytes <= 64, got %d (%q)", len(gotLong), gotLong)
	}
	if !utf8.ValidString(gotLong) {
		t.Fatalf("expected valid UTF-8 after byte truncation, got %q", gotLong)
	}
	if !strings.HasSuffix(gotLong, "__del_999_1734250000") {
		t.Fatalf("expected __del_999_1734250000 suffix preserved, got %q", gotLong)
	}

	// 中文错误消息按 512 字节截断后不超限且不破坏字符边界
	longErr := strings.Repeat("权限不足", 200)
	truncErr := truncateUTF8Bytes(longErr, 512)
	if len(truncErr) > 512 || !utf8.ValidString(truncErr) {
		t.Fatalf("expected valid UTF-8 <= 512 bytes, got len=%d valid=%v", len(truncErr), utf8.ValidString(truncErr))
	}

	// 同秒删除两个同前缀用户不会产生唯一键碰撞
	a := formatDeletedUsername(strings.Repeat("a", 64), 1, 1734250000)
	b := formatDeletedUsername(strings.Repeat("a", 64), 2, 1734250000)
	if a == b {
		t.Fatalf("expected distinct archived usernames for distinct user IDs, got %q", a)
	}
}

func TestSeedAdminBcryptHashValid(t *testing.T) {
	// 校验 deploy/sql/002_iam_seed.sql 中预置的 admin 密码哈希确实对应 Admin@123456
	const seedHash = "$2a$10$Wa6WWkUUd9DXeUBK6fhnP.wzVC.BpH2vWqvEVGkJDOpCAJ2Goq9VG"
	if err := bcrypt.CompareHashAndPassword([]byte(seedHash), []byte("Admin@123456")); err != nil {
		t.Fatalf("seed SQL admin bcrypt hash mismatch: %v", err)
	}
}
