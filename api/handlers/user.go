package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rangodisco/yhar/api/common"
	"github.com/rangodisco/yhar/api/dto/request"
	"github.com/rangodisco/yhar/api/dto/response"
	"github.com/rangodisco/yhar/api/services"
)

type UserHandler struct {
	auth  *services.AuthService
	users *services.UserService
}

func NewUserHandler(a *services.AuthService, u *services.UserService) *UserHandler {
	return &UserHandler{auth: a, users: u}
}

func (h *UserHandler) GetUser(c *gin.Context) {
	queriedID := c.Param("userID")
	var user *response.User
	var intID int64
	var err error

	if queriedID == "me" {
		rawUser, exists := c.Get("user")
		if !exists {
			common.RespondWithError(c, http.StatusUnauthorized, errors.New("context's user not found"), "Unauthorized")
			return
		}

		passport, ok := rawUser.(*request.UserPassport)
		if !ok {
			common.RespondWithError(c, http.StatusUnauthorized, errors.New("unable to convert context's to model"), "Unauthorized")
			return
		}

		intID = passport.ID
	} else {
		intID, err = strconv.ParseInt(queriedID, 10, 64)
		if err != nil {
			common.RespondWithError(c, http.StatusBadRequest, err, "Invalid user ID")
			return
		}
	}

	user, err = h.users.GetByID(c.Request.Context(), intID)
	if err != nil {
		common.RespondWithError(c, http.StatusNotFound, err, "User not found")
		return
	}

	common.RespondWithData(c, http.StatusOK, user)
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	ctx := c.Request.Context()

	var input request.RegisterRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		common.RespondWithError(c, http.StatusBadRequest, err, err.Error())
		return
	}

	user, err := h.auth.RegisterUser(ctx, input)
	if err != nil {
		common.RespondWithError(c, http.StatusInternalServerError, err, "Unable to register user")
		return
	}

	common.RespondWithData(c, http.StatusCreated, gin.H{"userID": user.ID})

}
