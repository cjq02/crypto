package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"crypto-api/internal/errors"
	"crypto-api/internal/logger"
)

type Response struct {
	Code    int         `json:"code"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}

const (
	ErrCodeValidationFailed = 1001
	ErrCodeAuthFailed       = 1002
	ErrCodeDatabaseError    = 2001
)

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{Code: 0, Data: data})
}

func Error(c *gin.Context, code int, msg string) {
	c.JSON(http.StatusOK, Response{Code: code, Message: msg})
}

func HandleError(c *gin.Context, appLogger *logger.Logger, err error) {
	if err == nil {
		return
	}
	appErr, ok := errors.IsAppError(err)
	if !ok {
		appErr = errors.WrapError(err)
	}
	if appErr.HTTPStatus >= http.StatusInternalServerError {
		appLogger.Error("错误: %s, 原始: %v, 路径: %s", appErr.Message, appErr.Err, c.Request.URL.Path)
	} else {
		appLogger.Warn("客户端错误: %s, 路径: %s", appErr.Message, c.Request.URL.Path)
	}
	c.JSON(appErr.HTTPStatus, Response{Code: appErr.Code, Message: appErr.Message})
}

func HandleGormError(c *gin.Context, appLogger *logger.Logger, err error, resourceName string) {
	if err == nil {
		return
	}
	if err == gorm.ErrRecordNotFound {
		appErr := errors.NewNotFoundError(resourceName + "不存在")
		c.JSON(appErr.HTTPStatus, Response{Code: appErr.Code, Message: appErr.Message})
		return
	}
	appErr := errors.NewDatabaseError(err)
	appLogger.Error("数据库错误: %v, 路径: %s", err, c.Request.URL.Path)
	c.JSON(appErr.HTTPStatus, Response{Code: appErr.Code, Message: appErr.Message})
}
