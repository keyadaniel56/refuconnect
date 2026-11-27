package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/keyadaniel56/refuconnect/backend/internal/auth"
	"github.com/keyadaniel56/refuconnect/backend/internal/config"
	"github.com/keyadaniel56/refuconnect/backend/internal/domain/users"
	"github.com/keyadaniel56/refuconnect/backend/internal/http/dto"
	"github.com/keyadaniel56/refuconnect/backend/pkg/response"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewAuthHandler(db *gorm.DB, cfg *config.Config) *AuthHandler {
	return &AuthHandler{db: db, cfg: cfg}
}

func (h *AuthHandler) Register(c *gin.Context) {
	if h.db == nil {
		response.Fail(c, http.StatusServiceUnavailable, "db_unavailable", "Database is not connected", nil)
		return
	}
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "validation_error", "Invalid registration payload", err.Error())
		return
	}

	req.Role = strings.TrimSpace(req.Role)
	req.Phone = strings.TrimSpace(req.Phone)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	req.PreferredLanguage = strings.TrimSpace(req.PreferredLanguage)
	if req.PreferredLanguage == "" {
		req.PreferredLanguage = "en"
	}

	if !req.Anonymous && req.Phone == "" && req.Email == "" {
		response.Fail(c, http.StatusBadRequest, "validation_error", "Phone or email is required unless anonymous", nil)
		return
	}
	if !req.Anonymous && len(req.Password) < 8 {
		response.Fail(c, http.StatusBadRequest, "validation_error", "Password must be at least 8 characters", nil)
		return
	}

	if req.Phone != "" {
		var count int64
		h.db.Model(&users.User{}).Where("phone = ?", req.Phone).Count(&count)
		if count > 0 {
			response.Fail(c, http.StatusConflict, "conflict", "Phone already registered", nil)
			return
		}
	}
	if req.Email != "" {
		var count int64
		h.db.Model(&users.User{}).Where("email = ?", req.Email).Count(&count)
		if count > 0 {
			response.Fail(c, http.StatusConflict, "conflict", "Email already registered", nil)
			return
		}
	}

	var passwordHash string
	if req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			response.Fail(c, http.StatusInternalServerError, "internal_error", "Failed to process password", nil)
			return
		}
		passwordHash = string(hash)
	}

	var locationZoneID *string
	if strings.TrimSpace(req.LocationZoneID) != "" {
		v := strings.TrimSpace(req.LocationZoneID)
		locationZoneID = &v
	}

	user := users.User{
		Role:              req.Role,
		Phone:             req.Phone,
		Email:             req.Email,
		PasswordHash:      passwordHash,
		DisplayName:       req.DisplayName,
		PreferredLanguage: req.PreferredLanguage,
		LocationZoneID:    locationZoneID,
		Anonymous:         req.Anonymous,
		Status:            "active",
	}
	if err := h.db.Create(&user).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, "db_error", "Failed to create user", nil)
		return
	}

	access, err := auth.GenerateToken(user.ID, user.Role, h.cfg.JWTSecret, time.Duration(h.cfg.JWTAccessTTLMinutes)*time.Minute)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "internal_error", "Failed to generate token", nil)
		return
	}
	refresh, err := auth.GenerateToken(user.ID, user.Role, h.cfg.JWTSecret, time.Duration(h.cfg.JWTRefreshTTLHours)*time.Hour)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "internal_error", "Failed to generate token", nil)
		return
	}

	response.OK(c, http.StatusCreated, dto.AuthResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		User:         toUserResponse(user),
	}, nil)
}

func (h *AuthHandler) Login(c *gin.Context) {
	if h.db == nil {
		response.Fail(c, http.StatusServiceUnavailable, "db_unavailable", "Database is not connected", nil)
		return
	}
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "validation_error", "Invalid login payload", err.Error())
		return
	}
	req.Phone = strings.TrimSpace(req.Phone)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Phone == "" && req.Email == "" {
		response.Fail(c, http.StatusBadRequest, "validation_error", "Phone or email is required", nil)
		return
	}

	var user users.User
	q := h.db.Model(&users.User{})
	if req.Email != "" {
		q = q.Where("email = ?", req.Email)
	} else {
		q = q.Where("phone = ?", req.Phone)
	}
	if err := q.First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Fail(c, http.StatusUnauthorized, "unauthorized", "Invalid credentials", nil)
			return
		}
		response.Fail(c, http.StatusInternalServerError, "db_error", "Failed to query user", nil)
		return
	}
	if user.PasswordHash == "" || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		response.Fail(c, http.StatusUnauthorized, "unauthorized", "Invalid credentials", nil)
		return
	}

	access, err := auth.GenerateToken(user.ID, user.Role, h.cfg.JWTSecret, time.Duration(h.cfg.JWTAccessTTLMinutes)*time.Minute)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "internal_error", "Failed to generate token", nil)
		return
	}
	refresh, err := auth.GenerateToken(user.ID, user.Role, h.cfg.JWTSecret, time.Duration(h.cfg.JWTRefreshTTLHours)*time.Hour)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "internal_error", "Failed to generate token", nil)
		return
	}

	response.OK(c, http.StatusOK, dto.AuthResponse{AccessToken: access, RefreshToken: refresh, User: toUserResponse(user)}, nil)
}

func (h *AuthHandler) Me(c *gin.Context) {
	if h.db == nil {
		response.Fail(c, http.StatusServiceUnavailable, "db_unavailable", "Database is not connected", nil)
		return
	}
	userID, _ := c.Get("user_id")
	id, _ := userID.(string)
	if id == "" {
		response.Fail(c, http.StatusUnauthorized, "unauthorized", "Missing authentication", nil)
		return
	}
	var user users.User
	if err := h.db.First(&user, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Fail(c, http.StatusNotFound, "not_found", "User not found", nil)
			return
		}
		response.Fail(c, http.StatusInternalServerError, "db_error", "Failed to query user", nil)
		return
	}
	response.OK(c, http.StatusOK, toUserResponse(user), nil)
}

func toUserResponse(u users.User) dto.UserResponse {
	return dto.UserResponse{
		ID:                u.ID,
		Role:              u.Role,
		Phone:             u.Phone,
		Email:             u.Email,
		DisplayName:       u.DisplayName,
		PreferredLanguage: u.PreferredLanguage,
		LocationZoneID:    u.LocationZoneID,
		Anonymous:         u.Anonymous,
		Status:            u.Status,
	}
}
