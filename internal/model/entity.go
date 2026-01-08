package model

import "time"

type Farm struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"not null"`
}

type IrrigationSector struct {
	ID     uint   `gorm:"primaryKey"`
	FarmID uint   `gorm:"not null;index"`
	Name   string `gorm:"not null"`
	Farm   Farm   `gorm:"foreignKey:FarmID"`
}

// IrrigationData: La tabla pesada.
// Índices compuestos vitales para performance:
// 1. idx_farm_time: Para filtrar por granja y rango de fechas.
// 2. idx_sector_time: Para filtrar por sector y rango de fechas.
type IrrigationData struct {
	ID                 uint      `gorm:"primaryKey"`
	FarmID             uint      `gorm:"not null;index:idx_farm_time"`
	IrrigationSectorID uint      `gorm:"not null;index:idx_sector_time"`
	StartTime          time.Time `gorm:"not null;index:idx_farm_time;index:idx_sector_time"`
	EndTime            time.Time `gorm:"not null"`
	NominalAmount      float32   `gorm:"type:numeric(10,2)"`
	RealAmount         float32   `gorm:"type:numeric(10,2)"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
}
