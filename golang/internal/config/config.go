package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/anti-projects/oss-backend/internal/keydb"
	"github.com/joho/godotenv"
)

// Config holds all application configuration loaded from environment variables.
//
// 規範對照：AGENT_SKILL_BACKEND.md §7.2 金鑰管理——所有機敏設定一律由 env 載入，
// 禁止硬編碼（G101）。本檔為 OSS PoC 垂直切片裁剪版，只保留 api / scheduler / worker
// 三進入點實際會用到的設定；結構與 helper 與 set-usc 完全一致，新增欄位照同樣模式擴充。
type Config struct {
	// Environment
	AppEnv   string
	APIPort  string
	WorkerID string

	// TrustedProxies：Gin 信任的 reverse proxy CIDR 清單（空 = 不信任任何 proxy，dev 直連）。
	TrustedProxies []string

	// PostgreSQL（RW / RO 讀寫分離）
	//   - DatabaseURL   ：寫入主庫（Insert/Update/Delete）
	//   - DatabaseROURL ：唯讀副本（Query）；空字串則不啟用 dbresolver，全部走主庫。
	DatabaseURL       string
	DatabaseROURL     string
	DBMaxConns        int
	DBMinConns        int
	DBConnMaxIdleTime time.Duration
	DBConnMaxLifetime time.Duration

	// KeyDB（cache / token / session；非任務佇列）
	KeyDBAddrs                 []string
	KeyDBPassword              string
	KeyDBClusterMode           bool
	KeyDBTLSEnabled            bool
	KeyDBCACertPath            string
	KeyDBTLSInsecureSkipVerify bool

	// RabbitMQ（任務佇列：scheduler 發 → worker 收）
	//   - RabbitMQURL     ：amqp://user:pass@host:5672/
	//   - RabbitMQQueue   ：任務佇列名稱（durable）
	//   - RabbitMQPrefetch：worker 端 QoS prefetch；限制單一 consumer 同時持有的未 ack 訊息數。
	RabbitMQURL      string
	RabbitMQQueue    string
	RabbitMQPrefetch int

	// PASETO
	PASETOSymmetricKey string
	AccessTokenTTL     time.Duration
	RefreshTokenTTL    time.Duration

	// CORS
	CORSAllowedOrigins []string

	// Admin bootstrap（系統無任何使用者時，用 env 建立第一個 admin）
	AdminEmail    string
	AdminPassword string

	// 金鑰 / 遷移 / 密碼政策（客戶「帳號與密碼管控機制」準則）
	BcryptCost             int
	MigrationSourceURL     string
	PasswordMinLength      int
	PasswordMinLengthAdmin int
	LoginMaxFailures       int
	LoginLockoutMinutes    int

	// API HTTP Server（AGENT_SKILL_BACKEND.md §8.1 請求限制）
	APIRateLimitRequests int
	APIRateLimitWindow   time.Duration
	APIBodyLimitBytes    int64
	APIMaxHeaderBytes    int
	APIReadHeaderTimeout time.Duration
	APIReadTimeout       time.Duration
	APIWriteTimeout      time.Duration
	APIIdleTimeout       time.Duration
	APIShutdownTimeout   time.Duration

	// Scheduler
	//   - CronDemoTask         ：示範任務 cron（scheduler 投遞一筆 WAREHOUSE_HEARTBEAT 任務到 RabbitMQ）
	//   - SchedulerDBMaxConns  ：scheduler 的 pgxpool 上限（只寫 schedule_log，設小即可）
	//   - SchedulerTaskTimeout ：每次 cron tick 的 context timeout
	CronDemoTask         string
	SchedulerDBMaxConns  int
	SchedulerDBMinConns  int
	SchedulerTaskTimeout time.Duration

	// Business
	DefaultBusinessNo string
}

// Load reads environment variables and returns a Config struct.
func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		AppEnv:   getEnv("APP_ENV", "development"),
		APIPort:  getEnv("API_PORT", "8080"),
		WorkerID: getEnv("WORKER_ID", "worker-1"),

		TrustedProxies: getEnvAsSlice("TRUSTED_PROXIES", nil),

		DatabaseURL:       getEnv("DATABASE_URL", "postgres://ossadmin:osspassword@localhost:5432/oss_next?sslmode=disable&client_encoding=UTF8"),
		DatabaseROURL:     getEnv("DATABASE_RO_URL", ""),
		DBMaxConns:        getEnvAsInt("DB_MAX_CONNS", 20),
		DBMinConns:        getEnvAsInt("DB_MIN_CONNS", 5),
		DBConnMaxIdleTime: getEnvAsDuration("DB_CONN_MAX_IDLE_TIME", 2*time.Minute),
		DBConnMaxLifetime: getEnvAsDuration("DB_CONN_MAX_LIFETIME", 10*time.Minute),

		KeyDBAddrs:                 keydb.ParseAddrs(getEnv("KEYDB_ADDR", "localhost:6379")),
		KeyDBPassword:              getEnv("KEYDB_PASSWORD", ""),
		KeyDBClusterMode:           getEnvAsBool("KEYDB_CLUSTER_MODE", false),
		KeyDBTLSEnabled:            getEnvAsBool("KEYDB_TLS_ENABLED", false),
		KeyDBCACertPath:            getEnv("KEYDB_CA_CERT_PATH", ""),
		KeyDBTLSInsecureSkipVerify: getEnvAsBool("KEYDB_TLS_INSECURE_SKIP_VERIFY", false),

		RabbitMQURL:      getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		RabbitMQQueue:    getEnv("RABBITMQ_QUEUE", "oss:tasks"),
		RabbitMQPrefetch: getEnvAsInt("RABBITMQ_PREFETCH", 10),

		PASETOSymmetricKey: getEnv("PASETO_SYMMETRIC_KEY", ""),
		AccessTokenTTL:     getEnvAsDuration("ACCESS_TOKEN_TTL", 15*time.Minute),
		RefreshTokenTTL:    getEnvAsDuration("REFRESH_TOKEN_TTL", 168*time.Hour),

		CORSAllowedOrigins: getEnvAsSlice("CORS_ALLOWED_ORIGINS", []string{"http://localhost:3000"}),

		AdminEmail:    getEnv("ADMIN_EMAIL", "admin@example.com"),
		AdminPassword: getEnv("ADMIN_PASSWORD", ""),

		BcryptCost:             getEnvAsInt("BCRYPT_COST", 12),
		MigrationSourceURL:     getEnv("MIGRATION_SOURCE_URL", "file:///migrations"),
		PasswordMinLength:      getEnvAsInt("PASSWORD_MIN_LENGTH", 8),
		PasswordMinLengthAdmin: getEnvAsInt("PASSWORD_MIN_LENGTH_ADMIN", 12),
		LoginMaxFailures:       getEnvAsInt("LOGIN_MAX_FAILURES", 5),
		LoginLockoutMinutes:    getEnvAsInt("LOGIN_LOCKOUT_MINUTES", 15),

		APIRateLimitRequests: getEnvAsInt("API_RATE_LIMIT_REQUESTS", 100),
		APIRateLimitWindow:   getEnvAsDuration("API_RATE_LIMIT_WINDOW", time.Minute),
		APIBodyLimitBytes:    getEnvAsInt64("API_BODY_LIMIT_BYTES", 2*1024*1024),
		APIMaxHeaderBytes:    getEnvAsInt("API_MAX_HEADER_BYTES", 10*1024*1024),
		APIReadHeaderTimeout: getEnvAsDuration("API_READ_HEADER_TIMEOUT", 15*time.Second),
		APIReadTimeout:       getEnvAsDuration("API_READ_TIMEOUT", 60*time.Second),
		APIWriteTimeout:      getEnvAsDuration("API_WRITE_TIMEOUT", 60*time.Second),
		APIIdleTimeout:       getEnvAsDuration("API_IDLE_TIMEOUT", 120*time.Second),
		APIShutdownTimeout:   getEnvAsDuration("API_SHUTDOWN_TIMEOUT", 30*time.Second),

		CronDemoTask:         getEnv("CRON_DEMO_TASK", "*/1 * * * *"),
		SchedulerDBMaxConns:  getEnvAsInt("SCHEDULER_DB_MAX_CONNS", 5),
		SchedulerDBMinConns:  getEnvAsInt("SCHEDULER_DB_MIN_CONNS", 2),
		SchedulerTaskTimeout: getEnvAsDuration("SCHEDULER_TASK_TIMEOUT", 1*time.Minute),

		DefaultBusinessNo: getEnv("DEFAULT_BUSINESS_NO", "711"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if n, err := strconv.ParseInt(value, 10, 64); err == nil {
			return n
		}
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if d, err := time.ParseDuration(value); err == nil {
			return d
		}
	}
	return defaultValue
}

// getEnvAsBool parses 1/true/yes/on (case-insensitive) as true. Invalid values
// fall back to defaultValue rather than silently becoming false — surfaces typos.
func getEnvAsBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	switch strings.ToLower(value) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return defaultValue
	}
}

func getEnvAsSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		parts := strings.Split(value, ",")
		result := make([]string, 0, len(parts))
		for _, p := range parts {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				result = append(result, trimmed)
			}
		}
		return result
	}
	return defaultValue
}
