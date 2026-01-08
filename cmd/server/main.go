package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"irrigation-api/internal/controller"
	"irrigation-api/internal/model"
	"irrigation-api/internal/repository"
	"irrigation-api/internal/service"
)

func main() {
	// 1. Configuración de Base de Datos
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=5432 sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"))

	// Reintentos de conexión (esperando a que Docker levante Postgres)
	var db *gorm.DB
	var err error
	for i := 0; i < 10; i++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			break
		}
		log.Println("Esperando a la base de datos...")
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatal("Fallo al conectar a la BD:", err)
	}

	// 2. Migraciones Automáticas
	db.AutoMigrate(&model.Farm{}, &model.IrrigationSector{}, &model.IrrigationData{})

	// 3. Data Seeding (Requisito del examen: Datos de prueba si está vacío)
	seedDatabase(db)

	// 4. Inyección de Dependencias
	analyticsRepo := repository.NewAnalyticsRepo(db)
	analyticsService := service.NewAnalyticsService(analyticsRepo)
	irrigationController := controller.NewIrrigationController(analyticsService)

	// 5. Router y Server
	r := gin.Default()

	// Middleware de logging básico (observabilidad)
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	v1 := r.Group("/v1")
	{
		v1.GET("/farms/:farm_id/irrigation/analytics", irrigationController.GetAnalytics)
	}

	// El servicio corre en puerto 8080 (interno), Nginx expondrá el 443
	log.Println("Servidor iniciando en puerto 8080...")
	r.Run(":8080")
}

// seedDatabase verifica si hay datos y si no, los crea
func seedDatabase(db *gorm.DB) {
	var count int64
	db.Model(&model.Farm{}).Count(&count)
	if count > 0 {
		return // Ya existen datos
	}

	log.Println("Iniciando Seeding de datos...")

	// Crear Granjas
	farms := []model.Farm{{Name: "Farm A"}, {Name: "Farm B"}}
	db.Create(&farms)

	// Crear Sectores
	sectors := []model.IrrigationSector{}
	for _, f := range farms {
		for i := 1; i <= 3; i++ {
			sectors = append(sectors, model.IrrigationSector{
				FarmID: f.ID,
				Name:   fmt.Sprintf("Sector %d-%d", f.ID, i),
			})
		}
	}
	db.Create(&sectors)

	// Crear ~2000 registros de riego distribuidos en 3 años (Current, Last, 2 Years Ago)
	// Para probar la comparación Year-Over-Year
	irrigationData := []model.IrrigationData{}
	years := []int{0, 1, 2} // Años hacia atrás

	for _, s := range sectors {
		for _, yearOffset := range years {
			baseDate := time.Now().AddDate(-yearOffset, 0, 0)
			// Generar datos para enero de cada año
			for d := 1; d <= 30; d++ {
				nominal := 10.0 + rand.Float32()*5.0
				realVal := nominal * (0.7 + rand.Float32()*0.3) // Eficiencia entre 0.7 y 1.0

				startTime := time.Date(baseDate.Year(), time.January, d, 8, 0, 0, 0, time.UTC)

				irrigationData = append(irrigationData, model.IrrigationData{
					FarmID:             s.FarmID,
					IrrigationSectorID: s.ID,
					StartTime:          startTime,
					EndTime:            startTime.Add(1 * time.Hour),
					NominalAmount:      nominal,
					RealAmount:         realVal,
				})
			}
		}
	}
	// Insertar por lotes para eficiencia
	db.CreateInBatches(irrigationData, 100)
	log.Println("Seeding completado.")
}
