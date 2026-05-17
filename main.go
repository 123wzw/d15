package main

import (
	"log"

	"influxql-proxy/cache"
	"influxql-proxy/circuitbreaker"
	"influxql-proxy/config"
	"influxql-proxy/converter"
	"influxql-proxy/grpcclient"
	"influxql-proxy/handlers"
	"influxql-proxy/repository"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	queryConverter := converter.NewQueryConverter()

	var tenantRepo repository.TenantRepositoryInterface
	realRepo, err := repository.NewTenantRepository(cfg)
	if err != nil {
		log.Printf("Warning: Failed to connect to PostgreSQL: %v", err)
		log.Println("Using mock repository for demo purposes")
		tenantRepo = repository.NewMockTenantRepository()
	} else {
		if err := realRepo.AutoMigrate(); err != nil {
			log.Printf("Warning: Failed to run migrations: %v", err)
		}
		tenantRepo = realRepo
	}

	var cacheService cache.CacheService
	redisCache, err := cache.NewRedisCache(cfg)
	if err != nil {
		log.Printf("Warning: Failed to create Redis cache: %v", err)
		log.Println("Using mock in-memory cache")
		cacheService = cache.NewMockCache(cfg.CacheTTLSeconds)
	} else {
		cacheService = redisCache
	}

	circuitBreaker := circuitbreaker.NewInfluxDBCircuitBreaker(cfg)

	grpcClient := grpcclient.NewMockInfluxGRPCClient(cfg)

	queryHandler := handlers.NewQueryHandler(cfg, queryConverter, tenantRepo, grpcClient, cacheService, circuitBreaker)

	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Content-Type", "application/json")
		c.Next()
	})

	api := r.Group("/api/v1")
	{
		api.POST("/query", queryHandler.HandleQuery)
		api.GET("/health", queryHandler.HealthCheck)
		api.GET("/metrics", queryHandler.GetMetrics)
	}

	log.Printf("Starting InfluxQL Proxy server on port %s", cfg.HTTPPort)
	log.Printf("Cache enabled: %v, TTL: %d seconds", cfg.CacheEnabled, cfg.CacheTTLSeconds)
	log.Printf("Circuit breaker enabled: %v, timeout: %dms, threshold: %d",
		cfg.CircuitBreakerEnabled, cfg.CircuitBreakerTimeoutMS, cfg.CircuitBreakerThreshold)

	if err := r.Run(":" + cfg.HTTPPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
