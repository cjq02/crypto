package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"crypto-api/internal/logger"
	"crypto-api/internal/model"
	"crypto-api/internal/response"
	"crypto-api/internal/service"
)

type AIModelHandler struct {
	aiModelService *service.AIModelService
	logger         *logger.Logger
}

func NewAIModelHandler(aiModelService *service.AIModelService, appLogger *logger.Logger) *AIModelHandler {
	return &AIModelHandler{aiModelService: aiModelService, logger: appLogger}
}

func (h *AIModelHandler) List(c *gin.Context) {
	configs, err := h.aiModelService.List()
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, configs)
}

func (h *AIModelHandler) Create(c *gin.Context) {
	var req model.CreateAIModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "参数错误: "+err.Error())
		return
	}
	cfg, err := h.aiModelService.Create(&req)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, cfg)
}

func (h *AIModelHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "无效的 ID")
		return
	}
	var req model.UpdateAIModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "参数错误: "+err.Error())
		return
	}
	cfg, err := h.aiModelService.Update(id, &req)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, cfg)
}

func (h *AIModelHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "无效的 ID")
		return
	}
	if err := h.aiModelService.Delete(id); err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, nil)
}

func (h *AIModelHandler) Select(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "无效的 ID")
		return
	}
	cfg, err := h.aiModelService.Select(id)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, cfg)
}

func (h *AIModelHandler) Test(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "无效的 ID")
		return
	}
	if err := h.aiModelService.Test(id); err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, "连接正常")
}

func (h *AIModelHandler) Duplicate(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "无效的 ID")
		return
	}
	cfg, err := h.aiModelService.Duplicate(id)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, cfg)
}
