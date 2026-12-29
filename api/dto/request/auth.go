package request

import "github.com/rangodisco/yhar/api/models"

type LoginRequest struct {
	Username string `json:"username" binding:"required,min=1,max=75"`
	Password string `json:"password" binding:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type RegisterRequest struct {
	Username   string          `json:"username" binding:"required,min=1,max=75"`
	Password   string          `json:"password" binding:"required"`
	ExternalID string          `json:"externalID" binding:"required"`
	Role       models.RoleName `json:"role"`
	IsPublic   bool            `json:"isPublic"`
}
