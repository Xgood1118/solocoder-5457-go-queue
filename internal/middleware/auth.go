package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type Role string

const (
	RoleWaiter  Role = "waiter"
	RoleManager Role = "manager"
)

const (
	ContextKeyRole   = "user_role"
	ContextKeyUserID = "user_id"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetHeader("X-User-Role")
		userID := c.GetHeader("X-User-Id")

		if role == "" {
			role = string(RoleWaiter)
		}

		if userID == "" {
			userID = "anonymous"
		}

		c.Set(ContextKeyRole, Role(role))
		c.Set(ContextKeyUserID, userID)

		c.Next()
	}
}

func ManagerOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get(ContextKeyRole)
		if !exists || role != RoleManager {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "manager permission required",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

func GetRole(c *gin.Context) Role {
	if role, exists := c.Get(ContextKeyRole); exists {
		return role.(Role)
	}
	return RoleWaiter
}

func GetUserID(c *gin.Context) string {
	if userID, exists := c.Get(ContextKeyUserID); exists {
		return userID.(string)
	}
	return "anonymous"
}

func IsManager(c *gin.Context) bool {
	return GetRole(c) == RoleManager
}

func IsValidRole(role string) bool {
	roleLower := strings.ToLower(role)
	return roleLower == string(RoleWaiter) || roleLower == string(RoleManager)
}
