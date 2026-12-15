package auth

import (
	"context"
	"errors"
	"time"

	kjwt "github.com/go-kratos/kratos/contrib/middleware/jwt/v3"
	golangjwt "github.com/golang-jwt/jwt/v5"
)

const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

// CustomClaims JWT 载荷结构（同时承载用户基础身份、双 Token 类型与 Redis 秒踢版本号）
type CustomClaims struct {
	UserID       int64    `json:"user_id"`    // 用户主键 ID
	Username     string   `json:"username"`   // 登录用户名
	Roles        []string `json:"roles"`      // 签发时的角色编码快照（仅作展示，真实鉴权以 IAM 实时角色为准）
	TokenVersion int64    `json:"ver"`        // Token 版本号，与 Redis iam:user:ver:{uid} 比对实现秒踢/退出失效
	TokenType    string   `json:"token_type"` // 令牌类型："access"（业务访问）或 "refresh"（仅换新令牌）
	golangjwt.RegisteredClaims
}

// GenerateTokenPair 同时签发 Access Token 和 Refresh Token
func GenerateTokenPair(
	secret string,
	accessTTL, refreshTTL time.Duration,
	userID int64,
	username string,
	roles []string,
	tokenVersion int64,
) (accessToken, refreshToken string, err error) {
	accessToken, err = signToken(secret, accessTTL, userID, username, roles, tokenVersion, TokenTypeAccess)
	if err != nil {
		return "", "", err
	}
	refreshToken, err = signToken(secret, refreshTTL, userID, username, roles, tokenVersion, TokenTypeRefresh)
	if err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

func signToken(
	secret string,
	ttl time.Duration,
	userID int64,
	username string,
	roles []string,
	tokenVersion int64,
	tokenType string,
) (string, error) {
	now := time.Now()
	claims := CustomClaims{
		UserID:       userID,
		Username:     username,
		Roles:        roles,
		TokenVersion: tokenVersion,
		TokenType:    tokenType,
		RegisteredClaims: golangjwt.RegisteredClaims{
			IssuedAt:  golangjwt.NewNumericDate(now),
			ExpiresAt: golangjwt.NewNumericDate(now.Add(ttl)),
		},
	}
	token := golangjwt.NewWithClaims(golangjwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ParseToken 手动解析并校验 JWT（给 RefreshToken 换新接口用）
func ParseToken(secret, tokenStr string) (*CustomClaims, error) {
	claims := &CustomClaims{}
	token, err := golangjwt.ParseWithClaims(tokenStr, claims, func(t *golangjwt.Token) (any, error) {
		if t.Method != golangjwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

// FromJWTContext 从 Kratos JWT 中间件注入的上下文中取出 CustomClaims
func FromJWTContext(ctx context.Context) (*CustomClaims, bool) {
	claims, ok := kjwt.FromContext(ctx)
	if !ok {
		return nil, false
	}
	custom, ok := claims.(*CustomClaims)
	return custom, ok
}
