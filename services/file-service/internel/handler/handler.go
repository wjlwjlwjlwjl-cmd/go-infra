package handler

import (
	"context"
	"go-infra/pkg/constants"
	"go-infra/services/file-service/internel/common"
	"go-infra/services/file-service/internel/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type FileHandler struct {
	file_service *service.FileService
}

func (h *FileHandler) Init(
	file_service *service.FileService,
) {
	h.file_service = file_service
}

func (h *FileHandler) PresignedUpload(
	c *gin.Context,
) {
	name := c.Query("name")           // 文件名
	suffix := c.Query("suffix")       // 文件后缀
	expires_raw := c.Query("expires") // 过期时间（分钟）
	ctx := context.Background()

	expires, err := strconv.Atoi(expires_raw)
	if err != nil {
		c.JSON(http.StatusBadRequest, common.Response{
			Code:   constants.INVALID_PARAM,
			ErrMsg: constants.GetErrMsg(constants.INVALID_PARAM),
		})
	}
	if expires <= 0 || name == "" || suffix == "" {
		c.JSON(http.StatusBadRequest, common.Response{
			Code:   constants.INVALID_PARAM,
			ErrMsg: constants.GetErrMsg(constants.INVALID_PARAM),
		})
	}
	file_id, url, code := h.file_service.PresignedUpload(ctx, name, suffix, int64(expires))
	c.JSON(http.StatusOK, common.Response{
		Code:   code,
		ErrMsg: constants.GetErrMsg(code),
		Data: common.FileUploadInfo{
			FileID: file_id,
			URL:    url,
			Code:   code,
		},
	})
}

func (h *FileHandler) PresignedDownload(
	c *gin.Context,
) {
	file_id := c.Query("file_id")
	expires_raw := c.Query("expires")
	ctx := context.Background()

	expires, err := strconv.Atoi(expires_raw)
	if err != nil {
		c.JSON(http.StatusBadRequest, common.Response{
			Code:   constants.INVALID_PARAM,
			ErrMsg: constants.GetErrMsg(constants.INVALID_PARAM),
		})
	}
	if expires <= 0 || file_id == "" {
		c.JSON(http.StatusBadRequest, common.Response{
			Code:   constants.INVALID_PARAM,
			ErrMsg: constants.GetErrMsg(constants.INVALID_PARAM),
		})
	}
	url, code := h.file_service.PresignedDownload(ctx, file_id, int64(expires))
	c.JSON(http.StatusOK, common.Response{
		Code:   code,
		ErrMsg: constants.GetErrMsg(code),
		Data: common.FileDownloadInfo{
			URL:  url,
			Code: code,
		},
	})
}
