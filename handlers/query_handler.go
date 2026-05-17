package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"influxql-proxy/cache"
	"influxql-proxy/circuitbreaker"
	"influxql-proxy/config"
	"influxql-proxy/converter"
	"influxql-proxy/grpcclient"
	"influxql-proxy/repository"

	"github.com/gin-gonic/gin"
)

type QueryHandler struct {
	config         *config.Config
	converter      *converter.QueryConverter
	tenantRepo     repository.TenantRepositoryInterface
	grpcClient     *grpcclient.MockInfluxGRPCClient
	cache          cache.CacheService
	circuitBreaker circuitbreaker.CircuitBreaker
}

func NewQueryHandler(
	cfg *config.Config,
	conv *converter.QueryConverter,
	repo repository.TenantRepositoryInterface,
	client *grpcclient.MockInfluxGRPCClient,
	cache cache.CacheService,
	cb circuitbreaker.CircuitBreaker,
) *QueryHandler {
	return &QueryHandler{
		config:         cfg,
		converter:      conv,
		tenantRepo:     repo,
		grpcClient:     client,
		cache:          cache,
		circuitBreaker: cb,
	}
}

type QueryRequest struct {
	SQL string `json:"sql" binding:"required"`
}

type QueryResponse struct {
	Success    bool        `json:"success"`
	InfluxQL   string      `json:"influxql,omitempty"`
	Data       interface{} `json:"data,omitempty"`
	Error      string      `json:"error,omitempty"`
	TenantID   string      `json:"tenant_id,omitempty"`
	FromCache  bool        `json:"from_cache,omitempty"`
}

func (h *QueryHandler) HandleQuery(c *gin.Context) {
	apiKey := c.GetHeader("X-API-Key")
	if apiKey == "" {
		c.JSON(http.StatusUnauthorized, QueryResponse{
			Success: false,
			Error:   "X-API-Key header is required",
		})
		return
	}

	var req QueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, QueryResponse{
			Success: false,
			Error:   "Invalid request body: " + err.Error(),
		})
		return
	}

	tenant, err := h.tenantRepo.GetByAPIKey(apiKey)
	if err != nil {
		c.JSON(http.StatusUnauthorized, QueryResponse{
			Success: false,
			Error:   "Invalid API key",
		})
		return
	}

	influxQL, err := h.converter.ConvertSQLToInfluxQL(req.SQL, tenant.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, QueryResponse{
			Success: false,
			Error:   "Query conversion failed: " + err.Error(),
		})
		return
	}

	cacheKey := h.cache.GenerateQueryKey(tenant.ID, influxQL)
	if cachedData, found := h.cache.Get(c.Request.Context(), cacheKey); found {
		c.JSON(http.StatusOK, QueryResponse{
			Success:   true,
			InfluxQL:  influxQL,
			Data:      cachedData,
			TenantID:  tenant.ID,
			FromCache: true,
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	grpcReq := &grpcclient.QueryRequest{
		Query:    influxQL,
		Org:      h.config.InfluxDBOrg,
		Bucket:   h.config.InfluxDBBucket,
		TenantID: tenant.ID,
	}

	resultRaw, err := h.circuitBreaker.Execute(ctx, func() (interface{}, error) {
		return h.grpcClient.ExecuteQuery(ctx, grpcReq)
	})

	if err != nil {
		statusCode := http.StatusInternalServerError
		errorMsg := "Query execution failed: " + err.Error()

		if err == circuitbreaker.ErrCircuitOpen {
			statusCode = http.StatusServiceUnavailable
			errorMsg = "Service temporarily unavailable due to high latency - please try again later"
		} else if err == circuitbreaker.ErrTimeout {
			statusCode = http.StatusServiceUnavailable
			errorMsg = "Query timeout - please try again later"
		}

		c.JSON(statusCode, QueryResponse{
			Success:  false,
			InfluxQL: influxQL,
			Error:    errorMsg,
			TenantID: tenant.ID,
		})
		return
	}

	result := resultRaw.(*grpcclient.QueryResult)

	go func() {
		if err := h.cache.Set(context.Background(), cacheKey, result.Data); err != nil {
			// Log error but don't fail the request
		}
	}()

	c.JSON(http.StatusOK, QueryResponse{
		Success:   true,
		InfluxQL:  influxQL,
		Data:      result.Data,
		TenantID:  tenant.ID,
		FromCache: false,
	})
}

func (h *QueryHandler) HealthCheck(c *gin.Context) {
	failureCount, state := 0, "N/A"
	
	if cb, ok := h.circuitBreaker.(*circuitbreaker.InfluxDBCircuitBreaker); ok {
		count, s := cb.GetMetrics()
		failureCount = count
		state = s
	}

	c.JSON(http.StatusOK, gin.H{
		"status":                   "healthy",
		"service":                  "influxql-proxy",
		"cache_enabled":            h.config.CacheEnabled,
		"circuit_breaker_enabled":  h.config.CircuitBreakerEnabled,
		"circuit_breaker_state":    state,
		"circuit_breaker_failures": failureCount,
	})
}

func (h *QueryHandler) GetMetrics(c *gin.Context) {
	failureCount, state := 0, "disabled"
	
	if cb, ok := h.circuitBreaker.(*circuitbreaker.InfluxDBCircuitBreaker); ok {
		count, s := cb.GetMetrics()
		failureCount = count
		state = s
	}

	c.JSON(http.StatusOK, gin.H{
		"cache": gin.H{
			"enabled":     h.config.CacheEnabled,
			"ttl_seconds": h.config.CacheTTLSeconds,
		},
		"circuit_breaker": gin.H{
			"enabled":          h.config.CircuitBreakerEnabled,
			"state":            state,
			"failure_count":    failureCount,
			"threshold":        h.config.CircuitBreakerThreshold,
			"timeout_ms":       h.config.CircuitBreakerTimeoutMS,
			"reset_timeout_ms": h.config.CircuitBreakerResetTimeoutMS,
		},
	})
}
