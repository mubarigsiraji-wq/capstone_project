package middlewares

import (
	"net/http"
	"slices"
	

	"github.com/gin-gonic/gin"
)

func RequireRole(allowRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")
		if role == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message":    "you dont have required roles to do this action",
				"is_success": false,
			})
return 
		}
	
		if !slices.Contains(allowRoles, role) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{

				"message":    "forbidden: insufficient role",
				"is_success": false,
			})
			return
		}
		c.Next()
	}
}