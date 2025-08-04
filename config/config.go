package config

import "os"

type App struct {
	AppPort string `json:"app_port"`
	AppEnv  string `json:"app_env"`

	JwtSecret string `json:"jwt_secret"`
	JwtIssuer string `json:"jwt_issuer"`
}

type Database struct {
	DBHost     	string `json:"db_host"`
	DBPort     	string `json:"db_port"`
	DBUser     	string `json:"db_user"`
	DBPassword 	string `json:"db_password"`
	DBName     	string `json:"db_name"`
	DBMaxOpen	string `json:"db_max_open"`
	DBMaxIdle	string `json:"db_max_idle"`
}

type Config struct {
	App      App      `json:"app"`
	Database Database `json:"database"`
}

func LoadConfig() (*Config, error) {
	cfg := &Config{
		App: App{
			AppPort:   os.Getenv("APP_PORT"),
			AppEnv:    os.Getenv("APP_ENV"),
			JwtSecret: os.Getenv("JWT_SECRET"),
			JwtIssuer: os.Getenv("JWT_ISSUER"),
		},
		Database: Database{
			DBHost:     os.Getenv("DB_HOST"),
			DBPort:     os.Getenv("DB_PORT"),
			DBUser:     os.Getenv("DB_USER"),
			DBPassword: os.Getenv("DB_PASSWORD"),
			DBName:     os.Getenv("DB_NAME"),
			DBMaxOpen: 	os.Getenv("DB_MAX_OPEN_CONNECTION"),
			DBMaxIdle: 	os.Getenv("DB_MAX_IDLE_CONNECTION"),
		},
	}

	return cfg, nil
}