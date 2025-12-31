package database

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/joho/godotenv"
)

var DB *gorm.DB

func ConnectDB() *gorm.DB {
	env := os.Getenv("BUILD_ENV")

	// Only load .env file in local
	if env == "" || env == "local" {
		err1 := godotenv.Load()
		if err1 != nil {
			log.Fatal("Error loading .env file")
		}
	}

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	db := os.Getenv("DB_NAME")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")

	// Validate required database environment variables
	if host == "" || port == "" || db == "" || user == "" || password == "" {
		log.Fatal("Missing required database environment variables")
	}

	var dsn string
	if env == "production" {
		// Production configuration with SSL verification
		sslMode := os.Getenv("DB_SSL_MODE")
		if sslMode == "" {
			sslMode = "disable" // Default to disable for external databases
		}

		dsn = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
			host, user, password, db, port, sslMode)

		// Add SSL certificate if provided
		if cacert := os.Getenv("DB_CA_CERT"); cacert != "" {
			dsn += fmt.Sprintf(" sslrootcert=%s", cacert)
		}
		if clientCert := os.Getenv("DB_CLIENT_CERT"); clientCert != "" {
			dsn += fmt.Sprintf(" sslcert=%s", clientCert)
		}
		if clientKey := os.Getenv("DB_CLIENT_KEY"); clientKey != "" {
			dsn += fmt.Sprintf(" sslkey=%s", clientKey)
		}
	} else {
		// Development configuration
		dsn = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
			host, user, password, db, port)
	}

	// Configure GORM logger
	// var gormLogger logger.Interface
	// if env == "production" {
	// 	gormLogger = logger.Default.LogMode(logger.Error)
	// } else {
	// 	gormLogger = logger.Default.LogMode(logger.Info)
	// }

	// Configure GORM with connection pooling and timeouts
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
		PrepareStmt:                              true,
		DisableForeignKeyConstraintWhenMigrating: false,
	}

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Configure connection pool
	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatal("Failed to get database instance:", err)
	}

	// Connection pool settings
	maxOpenConns := 25
	maxIdleConns := 5
	connMaxLifetime := time.Hour

	// Parse connection pool settings from environment if provided
	if maxOpen := os.Getenv("DB_MAX_OPEN_CONNS"); maxOpen != "" {
		if parsed, err := strconv.Atoi(maxOpen); err == nil {
			maxOpenConns = parsed
		}
	}
	if maxIdle := os.Getenv("DB_MAX_IDLE_CONNS"); maxIdle != "" {
		if parsed, err := strconv.Atoi(maxIdle); err == nil {
			maxIdleConns = parsed
		}
	}
	if lifetime := os.Getenv("DB_CONN_MAX_LIFETIME"); lifetime != "" {
		if parsed, err := time.ParseDuration(lifetime); err == nil {
			connMaxLifetime = parsed
		}
	}

	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetConnMaxLifetime(connMaxLifetime)
	sqlDB.SetConnMaxIdleTime(15 * time.Minute)

	// Test the connection
	if err := sqlDB.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	return DB
}
