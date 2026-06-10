package middleware

import (
	"net/http"
	"strings"
	"github.com/gin-gonic/gin"
	"github.com/CodingFervor/distributed-scheduler/pkg/jwt"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" { c.JSON(http.StatusUnauthorized, gin.H{"error": "missing auth"}); c.Abort(); return }
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid format"}); c.Abort(); return
		}
		claims, err := jwt.Parse(parts[1])
		if err != nil { c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"}); c.Abort(); return }
		if uid, ok := claims["user_id"].(float64); ok { c.Set("user_id", int64(uid)) }
		if tid, ok := claims["tenant_id"].(float64); ok { c.Set("tenant_id", int64(tid)) }
		if role, ok := claims["role"].(string); ok { c.Set("role", role) }
		c.Next()
	}
}

func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if c.Request.Method == "OPTIONS" { c.AbortWithStatus(204); return }
		c.Next()
	}
}
