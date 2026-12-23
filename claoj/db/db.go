package db

import (
	"log"
	"time"

	"github.com/CLAOJ/claoj/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// Connect opens the GORM connection to MySQL using the configured DSN.
// Django-era tables are still owned by Django migrations; v2 creates only the
// tables in models.V2OwnedModels (see models.MigrateV2Owned). Never AutoMigrate
// a Django model.
func Connect() {
	cfg := config.C.Database
	if cfg.DSN == "" {
		log.Println("db: no DSN configured, skipping connection")
		return
	}

	gormCfg := &gorm.Config{}
	if config.C.Server.Mode == "release" {
		gormCfg.Logger = logger.Default.LogMode(logger.Silent)
	} else {
		gormCfg.Logger = logger.Default.LogMode(logger.Info)
	}

	var err error
	DB, err = gorm.Open(mysql.New(mysql.Config{
		DSN:                       cfg.DSN,
		SkipInitializeWithVersion: false,
	}), gormCfg)
	if err != nil {
		log.Fatalf("db: failed to connect: %v", err)
	}

	sqlDB, _ := DB.DB()
	sqlDB.SetMaxOpenConns(100)
	// Keep a burst's connections for the next one: with fewer idle than open,
	// every query over the limit pays for a new connection.
	sqlDB.SetMaxIdleConns(100)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	log.Println("db: connected successfully")
}