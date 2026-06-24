package gormhelper

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Repository is a generic base interface for all GORM-backed repositories.
// T should be the concrete repository interface (e.g. UserRepository).
type Repository[T any] interface {
	WithTx(tx *gorm.DB) T
}

type GormHelperConfig struct {
	Host     string
	Port     uint32
	Database string
	Schema   string
	Username string
	Password string
}

func NewGormHelper(config *GormHelperConfig, opts ...GormHelperOption) (*gorm.DB, error) {
	options := defaultOptions()
	for _, opt := range opts {
		opt(options)
	}

	dsn := buildDSN(config)

	gormLogger := logger.New(
		newStdLogger(),
		logger.Config{
			SlowThreshold:             options.slowThreshold,
			LogLevel:                  options.logLevel,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("gormhelper: failed to open connection: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("gormhelper: failed to get sql.DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(options.maxIdleConns)
	sqlDB.SetMaxOpenConns(options.maxOpenConns)
	sqlDB.SetConnMaxLifetime(options.connMaxLifetime)
	sqlDB.SetConnMaxIdleTime(options.connMaxIdleTime)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("gormhelper: failed to ping database: %w", err)
	}

	if len(options.autoMigrate) > 0 {
		if err := db.AutoMigrate(options.autoMigrate...); err != nil {
			return nil, fmt.Errorf("gormhelper: auto migration failed: %w", err)
		}
	}

	return db, nil
}

func buildDSN(config *GormHelperConfig) string {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=disable",
		config.Host,
		config.Username,
		config.Password,
		config.Database,
		config.Port,
	)
	if config.Schema != "" {
		dsn += fmt.Sprintf(" search_path=%s", config.Schema)
	}
	return dsn
}

type stdLogger struct {
	logger *log.Logger
}

func newStdLogger() *stdLogger { return &stdLogger{logger: log.New(os.Stdout, "\r\n", log.LstdFlags)} }

func (s *stdLogger) Printf(format string, args ...interface{}) {
	s.logger.Printf(format, args...)
}
