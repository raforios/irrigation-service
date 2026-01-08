package service

import (
	"irrigation-api/internal/repository"
	"math"
	"time"
)

type AnalyticsService struct {
	repo *repository.AnalyticsRepo
}

// NewAnalyticsService es el constructor que faltaba (Solución Error 1)
func NewAnalyticsService(repo *repository.AnalyticsRepo) *AnalyticsService {
	return &AnalyticsService{repo: repo}
}

// Estructuras de respuesta para el JSON
type AnalyticsResponse struct {
	FarmID     uint              `json:"farm_id"`
	Metrics    MetricsDetail     `json:"metrics"`
	TimeSeries []TimeSeriesPoint `json:"time_series,omitempty"`
}

type MetricsDetail struct {
	TotalVolume      float64        `json:"total_irrigation_volume_mm"`
	AvgEfficiency    float64        `json:"average_efficiency"`
	EventCount       int64          `json:"events_count"`
	SamePeriodMinus1 *MetricsDetail `json:"same_period_-1_year,omitempty"`
	SamePeriodMinus2 *MetricsDetail `json:"same_period_-2_years,omitempty"`
}

type TimeSeriesPoint struct {
	Date          string  `json:"date"`
	NominalAmount float64 `json:"nominal_amount"`
	RealAmount    float64 `json:"real_amount"`
}

func (s *AnalyticsService) GetAnalytics(farmID uint, sectorID *uint, start, end time.Time, agg string) (*AnalyticsResponse, error) {
	// 1. Obtener datos del periodo actual
	currentStats, err := s.repo.GetStats(farmID, sectorID, start, end)
	if err != nil {
		return nil, err
	}

	// 2. Calcular fechas para años anteriores (Year-Over-Year)
	startMinus1 := start.AddDate(-1, 0, 0)
	endMinus1 := end.AddDate(-1, 0, 0)
	startMinus2 := start.AddDate(-2, 0, 0)
	endMinus2 := end.AddDate(-2, 0, 0)

	// 3. Obtener datos históricos
	statsMinus1, _ := s.repo.GetStats(farmID, sectorID, startMinus1, endMinus1)
	statsMinus2, _ := s.repo.GetStats(farmID, sectorID, startMinus2, endMinus2)

	// 4. Obtener serie de tiempo (opcional, para graficas)
	tsData, _ := s.repo.GetTimeSeries(farmID, sectorID, start, end, agg)

	// Convertir serie de tiempo del repo a respuesta del servicio
	var timeSeries []TimeSeriesPoint
	for _, p := range tsData {
		timeSeries = append(timeSeries, TimeSeriesPoint{
			Date:          p.Date,
			NominalAmount: p.NominalAmount,
			RealAmount:    p.RealAmount,
		})
	}

	// 5. Construir respuesta completa (Solución Error 2: Aquí USAMOS las variables statsMinus1/2)
	resp := &AnalyticsResponse{
		FarmID: farmID,
		Metrics: MetricsDetail{
			TotalVolume:   currentStats.TotalReal,
			AvgEfficiency: calculateEfficiency(currentStats.TotalReal, currentStats.TotalNominal),
			EventCount:    currentStats.EventCount,
			// Mapeamos recursivamente los años anteriores
			SamePeriodMinus1: mapToDetail(statsMinus1),
			SamePeriodMinus2: mapToDetail(statsMinus2),
		},
		TimeSeries: timeSeries,
	}

	return resp, nil
}

// Helper para evitar código repetido
func mapToDetail(stats repository.AggregatedStats) *MetricsDetail {
	if stats.EventCount == 0 {
		return nil // No mostramos datos si no hubo riego ese año
	}
	return &MetricsDetail{
		TotalVolume:   stats.TotalReal,
		AvgEfficiency: calculateEfficiency(stats.TotalReal, stats.TotalNominal),
		EventCount:    stats.EventCount,
	}
}

func calculateEfficiency(real, nominal float64) float64 {
	if nominal == 0 {
		return 0
	}
	// Redondeamos a 2 decimales para limpieza
	efficiency := real / nominal
	return math.Round(efficiency*100) / 100
}
