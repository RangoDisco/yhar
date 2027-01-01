package handlers

import (
	"archive/zip"
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rangodisco/yhar/api/common"
	"github.com/rangodisco/yhar/api/importers"
	"github.com/rangodisco/yhar/api/services"
)

type ImportHandler struct {
	listenBrainz  *importers.ListenBrainzImporter
	importService *services.ImportService
}

func NewImportHandler(listenBrainz *importers.ListenBrainzImporter, service *services.ImportService) *ImportHandler {
	return &ImportHandler{
		listenBrainz:  listenBrainz,
		importService: service,
	}
}

func (h *ImportHandler) UploadListenBrainz(c *gin.Context) {
	user, err := common.GetUserFromContext(c)
	if err != nil {
		common.RespondWithError(c, http.StatusUnauthorized, errors.New("context's user not found"), "Unauthorized")
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		common.RespondWithError(c, http.StatusBadRequest, err, "No file provided")
		return
	}

	src, err := file.Open()
	if err != nil {
		common.RespondWithError(c, http.StatusBadRequest, err, "Unable to open provided file")
		return
	}
	defer src.Close()

	zipFile, err := zip.NewReader(src, file.Size)
	if err != nil {
		common.RespondWithError(c, http.StatusBadRequest, err, "File is not a valid zip")
		return
	}

	err = h.importService.SaveListensFiles(zipFile, filepath.Join("import/listenbrainz", strconv.FormatInt(user.ID, 10)))
	if err != nil {
		common.RespondWithError(c, http.StatusInternalServerError, err, "Unable to save the export")
		return
	}

	// Start a routine to import the listens asynchronously
	go h.listenBrainz.Import(context.WithoutCancel(c.Request.Context()), user.ID, user.Username)

	common.RespondWithData(c, http.StatusAccepted, gin.H{
		"success": true,
	})
}
