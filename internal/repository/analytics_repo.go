package repository

import (
	"gorm.io/gorm"
	"time"
)

type AnalyticsRepo struct {
	db *gorm.DB
}

func NewAnalyticsRepo(db *gorm.DB) *AnalyticsRepo {
	return &AnalyticsRepo{db: db}
}

// Estructura auxiliar para recibir los datos crudos de la BD
type AggregatedStats struct {
	TotalNominal float64
	TotalReal    float64
	EventCount   int64
	MinEfficiency float64
	MaxEfficiency float64
}

type TimeSeriesPoint struct {
	Date          string
	NominalAmount float64
	RealAmount    float64
	EventCount    int64
}

func (r *AnalyticsRepo) GetStats(farmID uint, sectorID *uint, start, end time.Time) (AggregatedStats, error) {
	var stats AggregatedStats
	
	query := r.db.Table("irrigation_data").
		Select(`
			COALESCE(SUM(nominal_amount), 0) as total_nominal,
			COALESCE(SUM(real_amount), 0) as total_real,
			COUNT(*) as event_count,
			COALESCE(MIN(CASE WHEN nominal_amount > 0 THEN real_amount/nominal_amount END), 0) as min_efficiency,
			COALESCE(MAX(CASE WHEN nominal_amount > 0 THEN real_amount/nominal_amount END), 0) as max_efficiency
		`).
		Where("farm_id = ? AND start_time BETWEEN ? AND ?", farmID, start, end)

	if sectorID != nil {
		query = query.Where("irrigation_sector_id = ?", *sectorID)
	}

	err := query.Scan(&stats).Error
	return stats, err
}

func (r *AnalyticsRepo) GetTimeSeries(farmID uint, sectorID *uint, start, end time.Time, interval string) ([]TimeSeriesPoint, error) {
	var points []TimeSeriesPoint
	
	// Postgres DATE_TRUNC para agrupar por día, semana o mes dinámicamente
	// Validar "interval" antes de pasar aquí para evitar inyección SQL (day, week, month)
	selectQuery := `
		TO_CHAR(DATE_TRUNC(?, start_time), 'YYYY-MM-DD') as date,
		COALESCE(SUM(nominal_amount), 0) as nominal_amount,
		COALESCE(SUM(real_amount), 0) as real_amount,
		COUNT(*) as event_count
	`
	
	query := r.db.Table("irrigation_data").
		Select(selectQuery, interval).
		Where("farm_id = ? AND start_time BETWEEN ? AND ?", farmID, start, end)

	if sectorID != nil {
		query = query.Where("irrigation_sector_id = ?", *sectorID)
	}

	err := query.Group("1").Order("1").Scan(&points).Error
	return points, err
}

