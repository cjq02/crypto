package middleware

import (
	"errors"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"crypto-api/internal/response"
)

// RenewalHeader 自动续期时通过该响应头返回新令牌
const RenewalHeader = "X-New-Token"

// tokenRenewalThreshold 令牌剩余有效期低于该时长时自动续期
const tokenRenewalThreshold = 48 * time.Hour

type AuthMiddleware struct {
	secretKey      string
	tokenGenerator func(userID uint64) (string, error)
}

func NewAuthMiddleware(secretKey string, tokenGenerator func(userID uint64) (string, error)) *AuthMiddleware {
	return &AuthMiddleware{secretKey: secretKey, tokenGenerator: tokenGenerator}
}

func (m *AuthMiddleware) JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !m.authenticateRequest(c, false) {
			return
		}
		c.Next()
	}
}

func (m *AuthMiddleware) JWTAuthAllowQueryToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !m.authenticateRequest(c, true) {
			return
		}
		c.Next()
	}
}

// OptionalJWTAuth 有令牌时按登录用户处理，无令牌时按游客继续（用于游客也能写入的接口）
func (m *AuthMiddleware) OptionalJWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.TrimSpace(c.GetHeader("Authorization")) == "" {
			c.Next()
			return
		}
		if !m.authenticateRequest(c, false) {
			return
		}
		c.Next()
	}
}

func (m *AuthMiddleware) authenticateRequest(c *gin.Context, allowQueryToken bool) bool {
	rawToken, tokenErr := m.extractToken(c, allowQueryToken)
	if tokenErr != nil {
		response.Error(c, response.ErrCodeAuthFailed, tokenErr.Error())
		c.Abort()
		return false
	}
	token, err := jwt.Parse(rawToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("无效的签名方法")
		}
		return []byte(m.secretKey), nil
	})
	if err != nil || !token.Valid {
		response.Error(c, response.ErrCodeAuthFailed, "无效的认证令牌")
		c.Abort()
		return false
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		response.Error(c, response.ErrCodeAuthFailed, "无效的令牌声明")
		c.Abort()
		return false
	}
	userID, ok := claims["user_id"].(float64)
	if !ok {
		response.Error(c, response.ErrCodeAuthFailed, "无效的用户ID")
		c.Abort()
		return false
	}
	c.Set("userID", uint64(userID))
	m.maybeRenew(c, claims, uint64(userID))
	return true
}

// maybeRenew 若令牌剩余有效期低于阈值，则签发新令牌并通过 RenewalHeader 返回
func (m *AuthMiddleware) maybeRenew(c *gin.Context, claims jwt.MapClaims, userID uint64) {
	if m.tokenGenerator == nil {
		return
	}
	exp, ok := claims["exp"].(float64)
	if !ok {
		return
	}
	if time.Unix(int64(exp), 0).Sub(time.Now()) >= tokenRenewalThreshold {
		return
	}
	newToken, err := m.tokenGenerator(userID)
	if err != nil {
		return
	}
	c.Header(RenewalHeader, newToken)
}

func (m *AuthMiddleware) extractToken(c *gin.Context, allowQueryToken bool) (string, error) {
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			return "", errors.New("认证令牌格式错误")
		}
		return parts[1], nil
	}
	if allowQueryToken {
		queryToken := strings.TrimSpace(c.Query("token"))
		if queryToken != "" {
			return queryToken, nil
		}
	}
	return "", errors.New("缺少认证令牌")
}
