package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"time"

	"example.com/m2-api-gateway/internal/auth"
	"example.com/m2-api-gateway/internal/cache"
	"example.com/m2-api-gateway/internal/ratelimit"
	"github.com/gin-gonic/gin"
)

const CUSTOMER_ID_HEADER = "X-Customer-ID"
const USER_ID_HEADER = "X-User-ID"
const AUTHENTICATED_HEADER = "X-Authenticated-User"

type Config struct {
	CustomerServiceURL *url.URL
	UpstreamTimeout    time.Duration
	MaxBodyBytes       int64
	Transport          http.RoundTripper
	Logger             *slog.Logger
}

type Handler struct {
	verifier        *auth.Verifier
	ipLimiter       *ratelimit.FixedWindow
	userLimiter     *ratelimit.FixedWindow
	catalogue       *cache.Catalogue
	customerProxy   *httputil.ReverseProxy
	upstreamTimeout time.Duration
	maxBodyBytes    int64
	logger          *slog.Logger
}

type customerIDKey struct{}

type errorResponse struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func New(config Config, verifier *auth.Verifier, ipLimiter *ratelimit.FixedWindow, userLimiter *ratelimit.FixedWindow, catalogue *cache.Catalogue) (*Handler, error) {
	if config.CustomerServiceURL == nil || verifier == nil || ipLimiter == nil || userLimiter == nil || catalogue == nil {
		return nil, errors.New("gateway dependencies are required")
	}
	if config.UpstreamTimeout <= 0 || config.MaxBodyBytes <= 0 {
		return nil, errors.New("gateway timeout and body limit must be positive")
	}
	logger := config.Logger
	if logger == nil {
		logger = slog.Default()
	}

	handler := &Handler{
		verifier:        verifier,
		ipLimiter:       ipLimiter,
		userLimiter:     userLimiter,
		catalogue:       catalogue,
		upstreamTimeout: config.UpstreamTimeout,
		maxBodyBytes:    config.MaxBodyBytes,
		logger:          logger,
	}

	handler.customerProxy = handler.newProxy(config.CustomerServiceURL, config.Transport)
	return handler, nil
}

func (h *Handler) Router() *gin.Engine {
	router := gin.New()

	router.Use(gin.Recovery())

	public := router.Group("")
	public.Use(h.limitByIP, h.limitBody)
	public.POST("/v1/customers", h.proxyCustomers)
	public.POST("/v1/sessions", h.proxyCustomers)
	public.POST("/v1/sessions/refresh", h.proxyCustomers)

	protected := router.Group("")
	protected.Use(h.limitByIP, h.authenticate, h.limitByUser, h.limitBody)
	protected.GET("/v1/customers/me", h.proxyCustomers)
	protected.GET("/v2/customers/me/subscriptions", h.proxyCustomers)
	protected.DELETE("/v1/sessions/current", h.proxyCustomers)
	protected.GET("/v1/plans", h.getCatalogues)

	return router
}

func (h *Handler) proxyCustomers(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.upstreamTimeout)
	defer cancel()

	req := c.Request.WithContext(ctx)
	h.customerProxy.ServeHTTP(c.Writer, req)
}

func (h *Handler) getCatalogues(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.upstreamTimeout)
	defer cancel()

	body, err := h.catalogue.Get(ctx)
	if err != nil {
		h.logger.Error("plan catalogue request failed", "error", err)
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			writeError(c, http.StatusGatewayTimeout, "upstream_timeout", "upstream service timed out")
			return
		}
		writeError(c, http.StatusBadGateway, "upstream_error", "upstream service is unavailable")
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", body)
}

func (h *Handler) newProxy(target *url.URL, transport http.RoundTripper) *httputil.ReverseProxy {
	proxy := &httputil.ReverseProxy{
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(target)
			request.Out.Header.Del(CUSTOMER_ID_HEADER)
			request.Out.Header.Del(USER_ID_HEADER)
			request.Out.Header.Del(AUTHENTICATED_HEADER)

			if customerId, ok := request.In.Context().Value(customerIDKey{}).(int64); ok {
				request.Out.Header.Set(CUSTOMER_ID_HEADER, strconv.FormatInt(customerId, 10))
			}
		},
		ErrorHandler: func(writer http.ResponseWriter, request *http.Request, err error) {
			h.logger.Error("customer service request failed", "error", err)
			if errors.Is(err, context.DeadlineExceeded) || errors.Is(request.Context().Err(), context.DeadlineExceeded) {
				writeHTTPError(h.logger, writer, http.StatusGatewayTimeout, "upstream_timeout", "upstream service timed out")
				return
			}
			writeHTTPError(h.logger, writer, http.StatusBadGateway, "upstream_error", "upstream service is unavailable")
		},
		ErrorLog: slog.NewLogLogger(h.logger.Handler(), slog.LevelError),
	}

	if transport != nil {
		proxy.Transport = transport
	}

	return proxy
}

func (h *Handler) limitByIP(c *gin.Context) {
	ip, err := peerIP(c.Request.RemoteAddr)
	if err != nil {
		writeError(c, http.StatusBadGateway, "invalid_request", "client address is invalid")
		c.Abort()
		return
	}
	h.applyLimit(c, h.ipLimiter, ip)
}

func (h *Handler) authenticate(c *gin.Context) {
	header := c.GetHeader("Authorization")
	scheme, token, found := strings.Cut(header, " ")

	if !found || !strings.EqualFold(scheme, "Bearer") || token == "" || strings.Contains(token, " ") {
		writeError(c, http.StatusUnauthorized, "unauthorized", "authentication is required")
		c.Abort()
		return
	}

	identity, err := h.verifier.Verify(token, auth.TOKEN_USE_ACCESS)
	if err != nil {
		writeError(c, http.StatusUnauthorized, "unauthorized", "authentication is required")
		c.Abort()
		return
	}
	c.Set("customerId", identity.CustomerID)
	c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), customerIDKey{}, identity.CustomerID))
	c.Next()
}

func (h *Handler) limitByUser(c *gin.Context) {
	customerId, exists := c.Get("customerId")
	id, ok := customerId.(int64)
	if !exists || !ok || id <= 0 {
		writeError(c, http.StatusUnauthorized, "unauthorized", "authentication is required")
		c.Abort()
		return
	}
	h.applyLimit(c, h.userLimiter, strconv.FormatInt(id, 10))
}

func (h *Handler) applyLimit(c *gin.Context, limiter *ratelimit.FixedWindow, key string) {
	allowed, retryAfter := limiter.Allow(key)

	if !allowed {
		seconds := int64(math.Ceil(retryAfter.Seconds()))
		if seconds == 1 {
			seconds = 1
		}

		c.Header("Retry-After", strconv.FormatInt(seconds, 10))
		writeError(c, http.StatusTooManyRequests, "rate_limited", "request rate limit exceeded")
		c.Abort()
		return
	}
	c.Next()
}

func (h *Handler) limitBody(c *gin.Context) {
	limitedBody := http.MaxBytesReader(c.Writer, c.Request.Body, h.maxBodyBytes)
	body, err := io.ReadAll(limitedBody)

	if closeErr := limitedBody.Close(); closeErr != nil {
		h.logger.Error("close request body", "error", closeErr)
		if err == nil {
			writeError(c, http.StatusBadRequest, "invalid_request", "request body could not be read")
			c.Abort()
			return
		}
	}

	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(c, http.StatusRequestEntityTooLarge, "request_too_large", "request body exceeds the allowed size")
		} else {
			writeError(c, http.StatusBadRequest, "invalid_request", "request body could not be read")
		}
		c.Abort()
		return
	}

	c.Request.Body = io.NopCloser(bytes.NewReader(body))
	c.Request.ContentLength = int64(len(body))
	c.Request.TransferEncoding = nil
	c.Next()
}

func peerIP(remoteAddr string) (string, error) {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return "", fmt.Errorf("split peer address: %w", err)
	}

	ip := net.ParseIP(host)
	if ip == nil {
		return "", errors.New("peer address is not an IP address")
	}

	return ip.String(), nil
}

func writeError(c *gin.Context, status int, code string, message string) {
	c.JSON(status, errorResponse{Error: errorDetail{Code: code, Message: message}})
}

func writeHTTPError(logger *slog.Logger, writer http.ResponseWriter, status int, code string, message string) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	if err := json.NewEncoder(writer).Encode(errorResponse{Error: errorDetail{Code: code, Message: message}}); err != nil {
		logger.Error("writer gateway error response", "error", err)
	}
}
