package middlewares

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rangodisco/yhar/api/common"
	"github.com/rangodisco/yhar/api/dto/request"
	"github.com/rangodisco/yhar/api/models"
)

func RequirePermissions(perms []models.PermissionName) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawUser, exists := c.Get("user")
		if !exists || rawUser == nil {
			common.RespondWithError(c, http.StatusUnauthorized, errors.New("no user found in context"), "Unauthorized")
			return
		}

		u, ok := rawUser.(*request.UserPassport)
		if !ok {
			common.RespondWithError(c, http.StatusInternalServerError, errors.New("unable to convert user to passport"), "Internal server error")
			return
		}
		uPerms := make(map[models.PermissionName]bool)
		for _, p := range u.Role.Permissions {
			uPerms[p.Name] = true
		}

		authorized := false
		for _, required := range perms {
			if uPerms[required] {
				authorized = true
				break
			}
		}

		if !authorized {
			common.RespondWithError(c, http.StatusForbidden, errors.New("user doesn't have the required permissions"), "Forbidden")
			return
		}
		c.Next()
	}
}
