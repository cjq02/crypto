package handler

import (
	"crypto-api/internal/logger"
	"crypto-api/internal/model"
	"crypto-api/internal/response"
	"crypto-api/internal/service"

	"github.com/gin-gonic/gin"
)

type SystemConfigHandler struct {
	systemConfigService *service.SystemConfigService
	logger              *logger.Logger
}

func NewSystemConfigHandler(systemConfigService *service.SystemConfigService, appLogger *logger.Logger) *SystemConfigHandler {
	return &SystemConfigHandler{systemConfigService: systemConfigService, logger: appLogger}
}

func (h *SystemConfigHandler) List(c *gin.Context) {
	configs, err := h.systemConfigService.List()
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, configs)
}

func (h *SystemConfigHandler) Update(c *gin.Context) {
	key := c.Param("key")
	var req model.SystemConfigUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "参数错误: "+err.Error())
		return
	}
	if err := h.systemConfigService.Set(key, req.ConfigValue); err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, nil)
}

func (h *SystemConfigHandler) Get(c *gin.Context) {
	key := c.Param("key")
	cfg, err := h.systemConfigService.Get(key)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, cfg)
}
