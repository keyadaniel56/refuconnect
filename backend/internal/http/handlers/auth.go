package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/keyadaniel56/refuconnect/backend/internal/http/dto"
	"github.com/keyadaniel56/refuconnect/backend/pkg/response"
)

type AuthHandler struct{}

func NewAuthHandler() *AuthHandler { return &AuthHandler{} }

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "validation_error", "Invalid registration payload", err.Error())
		return
	}
	response.OK(c, http.StatusNotImplemented, gin.H{"message": "Registration endpoint scaffolded"}, nil)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "validation_error", "Invalid login payload", err.Error())
		return
	}
	response.OK(c, http.StatusNotImplemented, gin.H{"message": "Login endpoint scaffolded"}, nil)
}

func (h *AuthHandler) Me(c *gin.Context) {
	response.OK(c, http.StatusNotImplemented, gin.H{"message": "Profile endpoint scaffolded"}, nil)
}
