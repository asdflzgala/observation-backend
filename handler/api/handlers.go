package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"observation-be/cmd/provider/services"
	"observation-be/handler/repositories"
)

// RegisterRoutes registers all API routes under /api
func RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api")

	api.GET("/devices", listDevicesHandler)
	api.GET("/devices/:id/logs", deviceLogsHandler)
	api.GET("/parameters/latest", latestParameterHandler)
	api.GET("/parameters/timeseries", parameterTimeseriesHandler)
	api.GET("/metrics/overview", metricsOverviewHandler)
}

func listDevicesHandler(c *gin.Context) {
	server := services.InitServer()
	repo := repositories.NewDeviceRepository()

	ctx := c.Request.Context()
	devices, total, err := repo.ListAll(ctx, server.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": devices,
		"total": total,
	})
}

func deviceLogsHandler(c *gin.Context) {
	server := services.InitServer()
	repo := repositories.NewDeviceLogRepository()

	idStr := c.Param("id")
	deviceID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid device id"})
		return
	}

	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 50
	}

	ctx := c.Request.Context()
	logs, err := repo.ListByDevice(ctx, server.DB, deviceID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": logs,
	})
}

func latestParameterHandler(c *gin.Context) {
	server := services.InitServer()
	repo := repositories.NewParameterLogRepository()

	ctx := c.Request.Context()
	p, err := repo.GetLatest(ctx, server.DB)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no parameter logs found"})
		return
	}

	c.JSON(http.StatusOK, p)
}

func parameterTimeseriesHandler(c *gin.Context) {
	server := services.InitServer()
	repo := repositories.NewParameterLogRepository()

	ctx := c.Request.Context()

	var fromTime, toTime time.Time
	var err error

	if fromStr := c.Query("from"); fromStr != "" {
		fromTime, err = time.Parse(time.RFC3339, fromStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid from time"})
			return
		}
	}

	if toStr := c.Query("to"); toStr != "" {
		toTime, err = time.Parse(time.RFC3339, toStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid to time"})
			return
		}
	}

	items, err := repo.ListInRange(ctx, server.DB, fromTime, toTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"points": items})
}

func metricsOverviewHandler(c *gin.Context) {
	server := services.InitServer()
	deviceRepo := repositories.NewDeviceRepository()
	logRepo := repositories.NewDeviceLogRepository()
	paramRepo := repositories.NewParameterLogRepository()

	ctx := c.Request.Context()

	// Parse "since" duration, default 24h
	sinceDurStr := c.DefaultQuery("since", "24h")
	sinceDur, err := time.ParseDuration(sinceDurStr)
	if err != nil {
		sinceDur = 24 * time.Hour
	}
	since := time.Now().Add(-sinceDur)

	devices, totalDevices, err := deviceRepo.ListAll(ctx, server.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var online, offline int64
	for _, d := range devices {
		if _, err := logRepo.GetLatestByDevice(ctx, server.DB, d.DeviceId); err == nil {
			online++
		} else {
			offline++
		}
	}

	paramCount, err := paramRepo.CountSince(ctx, server.DB, since)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rainHigh, extremeHigh, err := paramRepo.CountHighProbs(ctx, server.DB, since, 0.7, 0.7)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"device_total":            totalDevices,
		"device_online":           online,
		"device_offline":          offline,
		"parameter_logs_count":    paramCount,
		"rain_high_count":         rainHigh,
		"extreme_temp_high_count": extremeHigh,
	})
}
