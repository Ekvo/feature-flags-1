// get and parse initial data from files or ENV variables
package config

import (
	"feature-flags-1/lib/validate"
	"fmt"
	"log"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// Config - contains url for database, server port with server network, secret key for jwt
type Config struct {
	DB         DataBaseConfig  `envPrefix:"DB_"`
	Cache      CacheLRUConfig  `envPrefix:"LRU_"`
	Migrations MigrationConfig `envPrefix:"MIGRATION_"`
	Server     ServerConfig    `envPrefix:"SRV_"`
}

// NewConfig - load data from ENV (file or ENV variables)
func NewConfig(pathToEnv string) (*Config, error) {
	log.Print("config: config start")

	cfg := &Config{}
	if err := cfg.parse(pathToEnv); err != nil {
		return nil, fmt.Errorf("config: env.Parse error - {%w};", err)
	}

	if err := validate.CheckObject(cfg); err != nil {
		return nil, fmt.Errorf("config: env.Parse error - {%w};", err)
	}

	log.Print("config: config created")

	return cfg, nil
}

// получаем данные из ENV, создаем на их основе DSN для бд, миграции
func (cfg *Config) parse(pathToEnv string) error {
	if err := godotenv.Load(pathToEnv); err != nil {
		// work with ENV
		log.Printf("config: .env file error - {%v};", err)
	}
	if err := env.Parse(cfg); err != nil {
		return err
	}

	cfg.DB.URL = cfg.DB.url()
	cfg.Migrations.DBURL = cfg.DB.URL + "?sslmode=disable"

	log.Print("config: parse end")

	return nil
}

type DataBaseConfig struct {
	Host     string `env:"HOST" validate:"required,noSpaceBeginEnd"`
	Port     uint16 `env:"PORT" validate:"required,gte=1,lte=65535"`
	User     string `env:"USER" validate:"required,noSpaceBeginEnd"`
	Password string `env:"PASSWORD" validate:"required"`
	Name     string `env:"NAME" validate:"required,noSpaceBeginEnd"`

	URL string `env:"-"` // не из env, не валидируем

	MaxConn           uint16        `env:"MAX_CONN" validate:"required,gte=1,lte=100"`
	MinConn           uint16        `env:"MIN_CONN" validate:"required,gte=0"`
	ConnMaxLifeTime   time.Duration `env:"CONN_MAX_LIFE_TIME" validate:"required,gt=0"`
	ConnMaxIdleTime   time.Duration `env:"CONN_MAX_IDLE_TIME" validate:"required,gt=0"`
	ConnTime          time.Duration `env:"CONN_TIMEOUT" validate:"required,gt=0"`
	HealthCheckPeriod time.Duration `env:"HEALTH_CHECK_PERIOD" validate:"required,gt=0"`
}

func (cfgDB *DataBaseConfig) url() string {
	return fmt.Sprintf(`postgresql://%s:%s@%s:%d/%s`,
		cfgDB.User,
		cfgDB.Password,
		cfgDB.Host,
		cfgDB.Port,
		cfgDB.Name,
	)
}

type CacheLRUConfig struct {
	Size int           `env:"SIZE" validate:"required,gte=1,lte=1000"`
	TTL  time.Duration `env:"TTL" validate:"required,gt=0"`
}

type MigrationConfig struct {
	PathToMigrations string `env:"PATH" validate:"required,noSpaceBeginEnd"`
	DBURL            string `env:"-"`
}

type ServerConfig struct {
	Port string `env:"PORT" validate:"required,isPositiveNumber"`
	HOST string `env:"HOST" validate:"required"`

	// время для ShutDown во время прекращения выполнения API
	ShutDown time.Duration `env:"SHUTDOWN" validate:"required,gt=0"`
}
