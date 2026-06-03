// Package keydb 封裝 KeyDB（Redis 相容）連線。
//
// 架構角色（與 set-usc 對齊，但「任務佇列」改由 internal/rabbitmq 負責）：
//   - 本專案 KeyDB 僅服務 cache / token / session，名空間靠 key prefix 區隔：
//     jti: / session: / force_logout: / login_fail:
//   - 任務佇列（scheduler → worker）改走 RabbitMQ（見 internal/rabbitmq）。
package keydb

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"strings"

	"github.com/redis/go-redis/v9"
)

// DialOptions 是建立 KeyDB 連線的統一輸入，集中所有來自 config 的欄位，
// 避免多處 redis.NewClient/NewClusterClient 各自處理 TLS / CA 載入造成走樣。
//
// 對應環境變數（見 internal/config/config.go）：
//   - Addrs              ← KEYDB_ADDR（逗號分隔的 cluster seed 清單；單一 addr 也可以）
//   - Password           ← KEYDB_PASSWORD
//   - ClusterMode        ← KEYDB_CLUSTER_MODE（prod 3-node cluster 設 true）
//   - TLSEnabled         ← KEYDB_TLS_ENABLED
//   - CACertPath         ← KEYDB_CA_CERT_PATH（TLS 啟用時必填）
//   - InsecureSkipVerify ← KEYDB_TLS_INSECURE_SKIP_VERIFY（僅供 dev／除錯）
type DialOptions struct {
	Addrs              []string
	Password           string
	ClusterMode        bool
	TLSEnabled         bool
	CACertPath         string
	InsecureSkipVerify bool
}

// ParseAddrs 把逗號分隔的 KEYDB_ADDR 拆成切片，空白會被 trim。
func ParseAddrs(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// NewClient 依 DialOptions 建立連向 KeyDB 的 client，以 redis.UniversalClient
// 介面回傳，方便消費端用同一型別涵蓋 cluster / 單機兩種實作。
// 回傳的 client 由呼叫端負責 Close()。
func NewClient(opts DialOptions) (redis.UniversalClient, error) {
	if len(opts.Addrs) == 0 {
		return nil, fmt.Errorf("keydb dial: at least one seed address is required")
	}

	var tlsCfg *tls.Config
	if opts.TLSEnabled {
		c, err := buildTLSConfig(opts.CACertPath, opts.InsecureSkipVerify)
		if err != nil {
			return nil, fmt.Errorf("keydb tls config: %w", err)
		}
		tlsCfg = c
	}

	if opts.ClusterMode {
		return redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:     opts.Addrs,
			Password:  opts.Password,
			TLSConfig: tlsCfg,
		}), nil
	}

	// 單機模式：dev / 測試用。只取第一個 addr，多筆會被忽略。
	return redis.NewClient(&redis.Options{
		Addr:      opts.Addrs[0],
		Password:  opts.Password,
		TLSConfig: tlsCfg,
	}), nil
}

// buildTLSConfig 把 CA pem 讀進 RootCAs；InsecureSkipVerify 僅供開發除錯。
func buildTLSConfig(caCertPath string, insecureSkipVerify bool) (*tls.Config, error) {
	cfg := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: insecureSkipVerify, //nolint:gosec // 僅 dev/除錯用；prod 由上層保證 false
	}

	if insecureSkipVerify {
		return cfg, nil
	}

	if caCertPath == "" {
		return nil, fmt.Errorf("KEYDB_CA_CERT_PATH is required when KEYDB_TLS_ENABLED=true and KEYDB_TLS_INSECURE_SKIP_VERIFY=false")
	}

	caPEM, err := os.ReadFile(caCertPath)
	if err != nil {
		return nil, fmt.Errorf("read CA cert %q: %w", caCertPath, err)
	}

	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		return nil, fmt.Errorf("parse CA cert %q: no valid PEM block found", caCertPath)
	}
	cfg.RootCAs = pool

	return cfg, nil
}
