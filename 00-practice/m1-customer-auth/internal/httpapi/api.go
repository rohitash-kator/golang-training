package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"example.com/customer-auth/internal/auth"
	"example.com/customer-auth/internal/customer"
	"example.com/customer-auth/internal/services"
	"github.com/gin-gonic/gin"
)

type AuthService interface {
	Signup(ctx context.Context, email string, password string, name string) (customer.Profile, error)
	Login(ctx context.Context, email string, password string) (auth.TokenPair, error)
	Refresh(ctx context.Context, refreshToken string) (auth.TokenPair, error)
	Logout(ctx context.Context, customerId int64, refreshToken string) error
}

type CustomerService interface {
	Profile(ctx context.Context, customerId int64) (customer.Profile, error)
	Subscriptions(ctx context.Context, customerId int64) ([]customer.Plan, error)
}

type Handler struct {
	auth      AuthService
	customers CustomerService
	tokens    *auth.TokenManager
	maxBody   int64
	logger    *slog.Logger
}

func New(authService AuthService, customerService CustomerService, tokens *auth.TokenManager, maxBody int64, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}

	return &Handler{
		auth:      authService,
		customers: customerService,
		tokens:    tokens,
		maxBody:   maxBody,
		logger:    logger,
	}
}

func (h *Handler) Router() *gin.Engine {
	router := gin.New()
	router.POST("/v1/customers", h.signup)
	router.POST("/v1/sessions", h.login)
	router.POST("/v1/sessions/refresh", h.refresh)

	protected := router.Group("")
	protected.Use(h.authenticate)
	protected.GET("/v1/customers/me", h.profile)
	protected.GET("/v1/customers/me/subscriptions", h.subscriptions)
	protected.DELETE("/v1/sessions/current", h.logout)

	return router
}

type signupRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type tokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type errorResponse struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (h *Handler) signup(ctx *gin.Context) {
	var req signupRequest
	if !h.decode(ctx, &req) {
		return
	}

	profile, err := h.auth.Signup(ctx.Request.Context(), req.Email, req.Password, req.Name)
	if errors.Is(err, customer.ErrorDuplicateEmail) {
		writeError(ctx, http.StatusConflict, "duplicate_email", "email is already registered")
		return
	}
	if errors.Is(err, services.ErrorInvalidInput) {
		writeError(ctx, http.StatusBadRequest, "invalid_request", "request body is invalid.")
		return
	}

	if err != nil {
		h.logger.Error("sign-up failed", "error", err)
		writeError(ctx, http.StatusInternalServerError, "internal_server_error", "request could not be completed")
		return
	}

	ctx.JSON(http.StatusCreated, profile)

}

func (h *Handler) login(ctx *gin.Context) {
	var req loginRequest

	if !h.decode(ctx, &req) {
		return
	}

	pair, err := h.auth.Login(ctx.Request.Context(), req.Email, req.Password)
	if errors.Is(err, services.ErrorInvalidCredentials) {
		writeError(ctx, http.StatusUnauthorized, "invalid_credentials", "email or password is incorrect")
		return
	}
	if err != nil {
		h.logger.Error("login failed", "error", err)
		writeError(ctx, http.StatusInternalServerError, "internal_server_error", "request could not be completed")
		return
	}

	ctx.JSON(http.StatusOK, pair)
}

func (h *Handler) refresh(ctx *gin.Context) {
	var req tokenRequest

	if !h.decode(ctx, &req) {
		return
	}

	pair, err := h.auth.Refresh(ctx.Request.Context(), req.RefreshToken)
	if errors.Is(err, services.ErrorUnauthorized) {
		writeError(ctx, http.StatusUnauthorized, "unauthorized", "authentication is required")
		return
	}
	if err != nil {
		h.logger.Error("token refresh failed", "error", err)
		writeError(ctx, http.StatusInternalServerError, "internal_server_error", "request could not be completed")
		return
	}

	ctx.JSON(http.StatusOK, pair)
}

func (h *Handler) logout(ctx *gin.Context) {
	var req tokenRequest

	if !h.decode(ctx, &req) {
		return
	}

	customerId, ok := extractCustomerId(ctx)
	if !ok {
		writeError(ctx, http.StatusUnauthorized, "unauthorized", "authentication is required")
		return
	}

	if err := h.auth.Logout(ctx.Request.Context(), customerId, req.RefreshToken); err != nil {
		if errors.Is(err, services.ErrorUnauthorized) {
			writeError(ctx, http.StatusUnauthorized, "unauthorized", "authentication is required")
			return
		}
		h.logger.Error("logout failed", "error", err)
		writeError(ctx, http.StatusInternalServerError, "internal_server_error", "request could not be completed")
		return
	}

	ctx.Status(http.StatusNoContent)
}

func (h *Handler) profile(ctx *gin.Context) {
	customerId, ok := extractCustomerId(ctx)
	if !ok {
		writeError(ctx, http.StatusUnauthorized, "unauthorized", "authentication is required")
		return
	}

	profile, err := h.customers.Profile(ctx.Request.Context(), customerId)
	if err != nil {
		if errors.Is(err, customer.ErrorCustomerNotFound) {
			writeError(ctx, http.StatusUnauthorized, "unauthorized", "authentication is required")
			return
		}
		h.logger.Error("profile lookup failed", "error", err)
		writeError(ctx, http.StatusInternalServerError, "internal_server_error", "request could not be completed")
		return
	}

	ctx.JSON(http.StatusOK, profile)
}

func (h *Handler) subscriptions(ctx *gin.Context) {
	customerId, ok := extractCustomerId(ctx)
	if !ok {
		writeError(ctx, http.StatusUnauthorized, "unauthorized", "authentication is required")
		return
	}

	plans, err := h.customers.Subscriptions(ctx.Request.Context(), customerId)
	if err != nil {
		h.logger.Error("subscription lookup failed", "error", err)
		writeError(ctx, http.StatusInternalServerError, "internal_server_error", "request could not be completed.")
		return
	}
	ctx.JSON(http.StatusOK, plans)
}

func (h *Handler) authenticate(ctx *gin.Context) {
	header := ctx.GetHeader("Authorization")
	scheme, token, found := strings.Cut(header, " ")

	if !found || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
		writeError(ctx, http.StatusUnauthorized, "unauthorized", "authentication is required")
		ctx.Abort()
		return
	}

	identity, err := h.tokens.Verify(strings.TrimSpace(token), auth.TOKEN_USE_ACCESS)
	if err != nil {
		writeError(ctx, http.StatusUnauthorized, "unauthorized", "authentication is required")
		ctx.Abort()
		return
	}

	ctx.Set("customerId", identity.CustomerID)
	ctx.Next()
}

func (h *Handler) decode(ctx *gin.Context, destination any) bool {
	ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, h.maxBody)
	decoder := json.NewDecoder(ctx.Request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		writeError(ctx, http.StatusBadRequest, "invalid_request", "request body is invalid.")
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(ctx, http.StatusBadRequest, "invalid_request", "request body is invalid.")
		return false
	}

	return true
}

func extractCustomerId(ctx *gin.Context) (int64, bool) {
	value, ok := ctx.Get("customerId")

	if !ok {
		writeError(ctx, http.StatusUnauthorized, "unauthorized", "authentication is required")
		ctx.Abort()
		return 0, false
	}

	id, ok := value.(int64)

	if !ok {
		writeError(ctx, http.StatusUnauthorized, "unauthorized", "authentication is required")
		ctx.Abort()
		return 0, false
	}

	return id, true
}

func writeError(ctx *gin.Context, status int, code string, message string) {
	ctx.JSON(status, errorResponse{Error: errorDetail{Code: code, Message: message}})
}
