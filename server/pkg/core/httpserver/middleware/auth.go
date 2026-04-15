package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sohu-mptc/dpilot/server/pkg/core/httpserver/response"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb/pgmodels"
	"github.com/sohu-mptc/dpilot/server/pkg/utils/jwtutils"
)

// AuthMiddleware JWT authentication middleware
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.AbortUnauthorized(c, "auth.missing_token", nil)
			return
		}

		// Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.AbortUnauthorized(c, "auth.invalid_format", nil)
			return
		}

		claims, err := jwtutils.ParseToken(parts[1], jwtSecret)
		if err != nil {
			response.AbortUnauthorized(c, "auth.invalid_token", nil)
			return
		}

		// Store user information in context
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Set("is_admin", claims.Role == pgmodels.RoleSysAdmin || claims.IsAdmin)

		c.Next()
	}
}

// AdminMiddleware admin permission middleware
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		roleValue, exists := c.Get("role")
		if !exists {
			response.AbortForbidden(c, "auth.admin_required", nil)
			return
		}

		role, _ := roleValue.(string)
		if role != pgmodels.RoleSysAdmin {
			response.AbortForbidden(c, "auth.admin_required", nil)
			return
		}

		c.Next()
	}
}
