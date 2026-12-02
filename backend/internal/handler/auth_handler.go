package handler

import (
	"github.com/gin-gonic/gin"

	"crypto-api/internal/logger"
	"crypto-api/internal/model"
	"crypto-api/internal/response"
	"crypto-api/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
	jwtService  *service.JWTService
	logger      *logger.Logger
}

func NewAuthHandler(authService *service.AuthService, jwtService *service.JWTService, appLogger *logger.Logger) *AuthHandler {
	return &AuthHandler{authService: authService, jwtService: jwtService, logger: appLogger}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "参数错误: "+err.Error())
		return
	}
	user, err := h.authService.Login(&req)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	token, err := h.jwtService.GenerateToken(user.ID)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, model.LoginResponse{
		Token: token,
		User:  h.authService.BuildUserInfo(user),
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	response.Success(c, nil)
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID, _ := c.Get("userID")
	user, err := h.authService.GetByID(userID.(uint64))
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, h.authService.BuildUserInfo(user))
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID, _ := c.Get("userID")
	var req model.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "参数错误: "+err.Error())
		return
	}
	if err := h.authService.ChangePassword(userID.(uint64), &req); err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, nil)
}
