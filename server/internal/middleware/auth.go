package middleware

import (
	"errors"
	"strings"

	"task-schedule-server/internal/common"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type JWTClaims struct {
	UserID   uint   `json:"userId"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func JWTAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			common.FailWithStatus(c, 401, common.ErrCodeUnauthorized, "未登录或缺少Token")
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			common.FailWithStatus(c, 401, common.ErrCodeTokenInvalid, "Token已失效或过期，请重新登录")
			c.Abort()
			return
		}

		claims, ok := token.Claims.(*JWTClaims)
		if !ok {
			common.FailWithStatus(c, 401, common.ErrCodeTokenInvalid, "无效的Token数据")
			c.Abort()
			return
		}

		c.Set("userId", claims.UserID)
		c.Set("username", claims.Username)
		c.Next()
	}
}

func GetUserID(c *gin.Context) (uint, error) {
	val, exists := c.Get("userId")
	if !exists {
		return 0, errors.New("user id not found in context")
	}
	id, ok := val.(uint)
	if !ok {
		return 0, errors.New("invalid user id type")
	}
	return id, nil
}

func GetUsername(c *gin.Context) string {
	val, exists := c.Get("username")
	if !exists {
		return ""
	}
	name, ok := val.(string)
	if !ok {
		return ""
	}
	return name
}
