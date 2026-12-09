package platform

import (
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is read from the environment once at startup.
type Config struct {
	DatabaseURL string
	HTTPAddr    string
	LogLevel    slog.Level
	Products    []string // enabled products; internal/app checks the names
	Keys        *Keyring
	FilesDir    string // must be backed up with the database
	// RunJobs false: this instance enqueues jobs but never works them, e.g. a second
	// instance in tests that runs with other products on the same database.
	RunJobs bool
	// SlowQuery is the query tracer's warn threshold.
	SlowQuery time.Duration
	// RootPassword is the first password of the root account, needed only until it exists.
	RootPassword string
	// TrustedProxies may set X-Forwarded-For; the client's address is read through them.
	TrustedProxies []netip.Prefix
}

// LoadConfig reads and validates every variable, reporting all problems at once.
func LoadConfig() (Config, error) {
	var errs []error
	cfg := Config{
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		HTTPAddr:     envOr("HTTP_ADDR", ":8080"),
		FilesDir:     envOr("FILES_DIR", "data/files"),
		RunJobs:      envOr("RUN_JOBS", "true") != "false",
		RootPassword: os.Getenv("ROOT_PASSWORD"),
	}
	for p := range strings.SplitSeq(os.Getenv("PRODUCTS"), ",") {
		if p = strings.TrimSpace(p); p != "" {
			cfg.Products = append(cfg.Products, p)
		}
	}
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	var err error
	if cfg.Keys, err = ParseKeys(os.Getenv("ENCRYPTION_KEYS")); err != nil {
		errs = append(errs, fmt.Errorf("ENCRYPTION_KEYS: %w", err))
	}
	if err := cfg.LogLevel.UnmarshalText([]byte(envOr("LOG_LEVEL", "info"))); err != nil {
		errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
	}
	if ms, err := strconv.Atoi(envOr("SLOW_QUERY_MS", "500")); err != nil {
		errs = append(errs, fmt.Errorf("SLOW_QUERY_MS: %w", err))
	} else {
		cfg.SlowQuery = time.Duration(ms) * time.Millisecond
	}
	for p := range strings.SplitSeq(os.Getenv("TRUSTED_PROXIES"), ",") {
		if p = strings.TrimSpace(p); p == "" {
			continue
		}
		if prefix, err := netip.ParsePrefix(p); err != nil {
			errs = append(errs, fmt.Errorf("TRUSTED_PROXIES: %w", err))
		} else {
			cfg.TrustedProxies = append(cfg.TrustedProxies, prefix.Masked())
		}
	}
	return cfg, errors.Join(errs...)
}

func envOr(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}
