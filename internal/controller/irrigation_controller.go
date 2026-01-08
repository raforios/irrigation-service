package controller

import (
	"net/http"
	"strconv"
	"time"

	"irrigation-api/internal/service"

	"github.com/gin-gonic/gin"
)

type IrrigationController struct {
	svc *service.AnalyticsService
}

func NewIrrigationController(svc *service.AnalyticsService) *IrrigationController {
	return &IrrigationController{svc: svc}
}

func (c *IrrigationController) GetAnalytics(ctx *gin.Context) {
	// 1. Validar Farm ID
	farmIDStr := ctx.Param("farm_id")
	farmID, err := strconv.ParseUint(farmIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid farm ID"})
		return
	}

	// 2. Parsear Query Params
	startDateStr := ctx.Query("start_date")
	endDateStr := ctx.Query("end_date")
	sectorIDStr := ctx.Query("sector_id")
	aggregation := ctx.DefaultQuery("aggregation", "daily")

	// Validar Fechas (Default: Últimos 30 días si no se envían)
	var start, end time.Time
	if startDateStr != "" && endDateStr != "" {
		start, _ = time.Parse("2006-01-02", startDateStr) // Formato YYYY-MM-DD
		end, _ = time.Parse("2006-01-02", endDateStr)
	} else {
		end = time.Now()
		start = end.AddDate(0, 0, -30)
	}

	// Validar Sector opcional
	var sectorID *uint
	if sectorIDStr != "" {
		id, err := strconv.ParseUint(sectorIDStr, 10, 32)
		if err == nil {
			uID := uint(id)
			sectorID = &uID
		}
	}

	// 3. Llamar al Servicio
	result, err := c.svc.GetAnalytics(uint(farmID), sectorID, start, end, aggregation)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
