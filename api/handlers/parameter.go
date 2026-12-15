package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/rangodisco/yhar/api/common"
	"github.com/rangodisco/yhar/api/services"
)

type ParameterHandler struct {
	service *services.ParameterService
}

func NewParameterHandler(service *services.ParameterService) *ParameterHandler {
	return &ParameterHandler{service: service}
}

func (h *ParameterHandler) GetIsSetup(c *gin.Context) {
	isSetup, err := h.service.IsSetup(c)
	if err != nil {
		common.RespondWithError(c, 500, err, "Unable to check setup status")
	}

	common.RespondWithData(c, 200, gin.H{"isSetup": isSetup})
}
