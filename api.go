package main

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// handles REST API endpoints
type APIServer struct {
	storage *Storage
	router  *gin.Engine
}

// creates a new API server
func NewAPIServer(storage *Storage) *APIServer {
	apiServer := &APIServer{
		storage: storage,
		router:  gin.Default(),
	}

	apiServer.setupRoutes()
	return apiServer
}

// configures API routes
func (api *APIServer) setupRoutes() {
	// Health check endpoint
	api.router.GET("/health", api.healthCheck)

	// Trading data endpoints
	api.router.GET("/trades", api.getTrades)
	api.router.GET("/candles", api.getCandles)
}

// healthCheck - handles health check requests
func (api *APIServer) healthCheck(c *gin.Context) {
	response := gin.H{"status": "ok"}
	c.JSON(http.StatusOK, response)
}

// getTrades handles get /trades requests
func (api *APIServer) getTrades(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol parameter is required"})
		return
	}

	// Parse date range parameters
	from_time, to_time := api.parseDateRange(c)

	// Parse limit (default 50)
	limit := 50
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, e := strconv.Atoi(limitStr); e == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	trades := api.storage.GetTrades(symbol, from_time, to_time, limit)
	c.JSON(http.StatusOK, trades)
}

// getCandles handles GET /candles requests
func (api *APIServer) getCandles(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol parameter is required"})
		return
	}

	interval := c.DefaultQuery("interval", "1m")

	// Validate interval parameter
	valid_intervals := map[string]bool{
		"1m": true, "5m": true, "15m": true, "1h": true,
	}
	if !valid_intervals[interval] {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid interval. Supported: 1m, 5m, 15m, 1h",
		})
		return
	}

	// Parse date range parameters
	from_time, to_time := api.parseDateRange(c)

	candles := api.storage.GetCandles(symbol, interval, from_time, to_time)
	c.JSON(http.StatusOK, candles)
}

// parseDateRange parses from_date and to_date parameters
func (api *APIServer) parseDateRange(c *gin.Context) (int64, int64) {
	now := time.Now()
	default_from_time := now.Add(-48 * time.Hour).UnixMilli()
	default_to_time := now.UnixMilli()

	fromTime := default_from_time
	toTime := default_to_time

	// Parse from_date parameter
	if fromDate := c.Query("from_date"); fromDate != "" {
		if parsed, e := time.Parse(time.RFC3339, fromDate); e == nil {
			fromTime = parsed.UnixMilli()
		} else if parsed, err := time.Parse("2006-01-02", fromDate); err == nil {
			fromTime = parsed.UnixMilli()
		}
	}

	// Parse to_date parameter
	if toDate := c.Query("to_date"); toDate != "" {
		if parsed, e := time.Parse(time.RFC3339, toDate); e == nil {
			toTime = parsed.UnixMilli()
		} else if parsed, err := time.Parse("2006-01-02", toDate); err == nil {
			toTime = parsed.Add(24*time.Hour - time.Second).UnixMilli()
		}
	}

	return fromTime, toTime
}

// Start starts the API server
func (api *APIServer) Start(port string) error {
	return api.router.Run(":" + port)
}
