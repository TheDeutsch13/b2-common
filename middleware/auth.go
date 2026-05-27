package middleware

import (
	"strings"

	commonjwt "github.com/TheDeutsch13/b2-common/jwt"
	"github.com/TheDeutsch13/b2-common/httperr"
	"github.com/gin-gonic/gin"
)

const (
	ContextUserIDKey = "userID"
	ContextEmailKey  = "email"
	ContextRoleKey   = "role"
)

func Auth(jwtManager *commonjwt.Manager) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		header := ctx.GetHeader("Authorization")
		if header == "" {
			httperr.Unauthorized(ctx, "authorization header required")
			ctx.Abort()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			httperr.Unauthorized(ctx, "invalid authorization header")
			ctx.Abort()
			return
		}

		claims, err := jwtManager.Parse(parts[1])
		if err != nil {
			httperr.Unauthorized(ctx, "invalid or expired token")
			ctx.Abort()
			return
		}

		ctx.Set(ContextUserIDKey, claims.UserID)
		ctx.Set(ContextEmailKey, claims.Email)
		ctx.Set(ContextRoleKey, claims.Role)
		ctx.Next()
	}
}

func RequireRole(role string) gin.HandlerFunc {
	return RequireAnyRole(role)
}

func RequireAnyRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}

	return func(ctx *gin.Context) {
		userRole, ok := GetRole(ctx)
		if !ok {
			httperr.Forbidden(ctx, "access denied")
			ctx.Abort()
			return
		}

		if _, exists := allowed[userRole]; !exists {
			httperr.Forbidden(ctx, "access denied")
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}

func GetRole(ctx *gin.Context) (string, bool) {
	value, exists := ctx.Get(ContextRoleKey)
	if !exists {
		return "", false
	}

	role, ok := value.(string)
	return role, ok
}

func GetUserID(ctx *gin.Context) (int64, bool) {
	value, exists := ctx.Get(ContextUserIDKey)
	if !exists {
		return 0, false
	}

	userID, ok := value.(int64)
	return userID, ok
}
