package config

import "os"

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBDsn      string

	RabbitMQURL string

	JWTSecret     string
	GatewayPort   string
	UserSvcAddr   string
	ReviewSvcAddr string
	NotifSvcAddr  string
}

func Load() *Config {
	cfg := &Config{
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBPort:        getEnv("DB_PORT", "3306"),
		DBUser:        getEnv("DB_USER", "codereview"),
		DBPassword:    getEnv("DB_PASSWORD", "codereview123"),
		DBName:        getEnv("DB_NAME", "codereview"),
		RabbitMQURL:   getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		JWTSecret:     getEnv("JWT_SECRET", "super-secret-key-change-in-production"),
		GatewayPort:   getEnv("GATEWAY_PORT", "8080"),
		UserSvcAddr:   getEnv("USER_SVC_ADDR", "localhost:50051"),
		ReviewSvcAddr: getEnv("REVIEW_SVC_ADDR", "localhost:50052"),
		NotifSvcAddr:  getEnv("NOTIF_SVC_ADDR", "localhost:50054"),
	}

	cfg.DBDsn = cfg.DBUser + ":" + cfg.DBPassword + "@tcp(" + cfg.DBHost + ":" + cfg.DBPort + ")/" + cfg.DBName + "?parseTime=true&charset=utf8mb4"

	return cfg
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
