package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port                       string
	Environment                string
	SwaggerEnabled             bool
	DatabaseURL                string
	DBMaxOpenConns             int
	DBMaxIdleConns             int
	DBConnMaxLifetime          time.Duration
	RunMigrationsOnStartup     bool
	JWTSecret                  string
	JWTAccessExpirationMinutes int
	JWTRefreshExpirationDays   int
	S3Endpoint                 string
	S3PublicURL                string
	S3Bucket                   string
	S3AccessKey                string
	S3SecretKey                string
	S3Region                   string
	S3UseSSL                   bool
}

func Load() *Config {
	env := getEnv("ENVIRONMENT", "local")
	isProd := env == "production"

	defaultS3Endpoint := "http://localhost:9000"
	defaultS3PublicURL := "http://localhost:9000"
	defaultS3Bucket := "finsense-assets"
	defaultS3Creds := "minioadmin"
	if isProd {
		defaultS3Endpoint = ""
		defaultS3PublicURL = ""
		defaultS3Bucket = ""
		defaultS3Creds = ""
	}

	return &Config{
		Port:                       getEnv("PORT", "8080"),
		Environment:                env,
		SwaggerEnabled:             getEnvAsBool("SWAGGER_ENABLED", true),
		DatabaseURL:                getEnv("DATABASE_URL", "postgres://finsense:finsense_secret@localhost:5432/finsense_db?sslmode=disable"),
		DBMaxOpenConns:             getEnvAsInt("DB_MAX_OPEN_CONNS", 25),
		DBMaxIdleConns:             getEnvAsInt("DB_MAX_IDLE_CONNS", 10),
		DBConnMaxLifetime:          getEnvAsDuration("DB_CONN_MAX_LIFETIME", 5*time.Minute),
		RunMigrationsOnStartup:     getEnvAsBool("RUN_MIGRATIONS_ON_STARTUP", !isProd),
		JWTSecret:                  getEnv("JWT_SECRET", "finsense_super_secret_jwt_key_local_development_2026_xyz"),
		JWTAccessExpirationMinutes: getEnvAsInt("JWT_ACCESS_EXPIRATION_MINUTES", 15),
		JWTRefreshExpirationDays:   getEnvAsInt("JWT_REFRESH_EXPIRATION_DAYS", 30),
		S3Endpoint:                 getEnv("S3_ENDPOINT", defaultS3Endpoint),
		S3PublicURL:                getEnv("S3_PUBLIC_URL", defaultS3PublicURL),
		S3Bucket:                   getEnv("S3_BUCKET", defaultS3Bucket),
		S3AccessKey:                getEnv("S3_ACCESS_KEY", defaultS3Creds),
		S3SecretKey:                getEnv("S3_SECRET_KEY", defaultS3Creds),
		S3Region:                   getEnv("S3_REGION", "us-east-1"),
		S3UseSSL:                   getEnvAsBool("S3_USE_SSL", false),
	}
}

func getEnv(key, defaultVal string) string {
	if val, exists := os.LookupEnv(key); exists && val != "" {
		return val
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	valStr := getEnv(key, "")
	if val, err := strconv.Atoi(valStr); err == nil {
		return val
	}
	return defaultVal
}

func getEnvAsBool(key string, defaultVal bool) bool {
	valStr := getEnv(key, "")
	if val, err := strconv.ParseBool(valStr); err == nil {
		return val
	}
	return defaultVal
}

func getEnvAsDuration(key string, defaultVal time.Duration) time.Duration {
	valStr := getEnv(key, "")
	if val, err := time.ParseDuration(valStr); err == nil {
		return val
	}
	return defaultVal
}
