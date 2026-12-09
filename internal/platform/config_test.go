package platform_test

import (
	"strings"
	"testing"
	"time"

	"github.com/taoworklabs/mmerp/internal/platform"
)

func TestLoadConfigNamesEveryBadVariable(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("LOG_LEVEL", "loud")
	t.Setenv("ENCRYPTION_KEYS", "1:short")
	t.Setenv("SLOW_QUERY_MS", "not-a-number")
	t.Setenv("TRUSTED_PROXIES", "10.0.0.0/8, nope")
	_, err := platform.LoadConfig()
	if err == nil {
		t.Fatal("want error")
	}
	for _, name := range []string{"DATABASE_URL", "LOG_LEVEL", "ENCRYPTION_KEYS", "SLOW_QUERY_MS", "TRUSTED_PROXIES"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error %q does not name %s", err, name)
		}
	}
}

func TestLoadConfigDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("ENCRYPTION_KEYS", "1:"+key(1))
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("LOG_LEVEL", "")
	cfg, err := platform.LoadConfig()
	if err != nil || cfg.HTTPAddr != ":8080" || cfg.FilesDir != "data/files" || !cfg.RunJobs ||
		cfg.SlowQuery != 500*time.Millisecond {
		t.Fatalf("cfg = %+v, err = %v", cfg, err)
	}
}

func TestLoadConfigSlowQuery(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("ENCRYPTION_KEYS", "1:"+key(1))
	t.Setenv("SLOW_QUERY_MS", "100")
	cfg, err := platform.LoadConfig()
	if err != nil || cfg.SlowQuery != 100*time.Millisecond {
		t.Fatalf("cfg = %+v, err = %v", cfg, err)
	}
}

func TestLoadConfigProducts(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("ENCRYPTION_KEYS", "1:"+key(1))
	t.Setenv("PRODUCTS", " hrm, ,sales")
	cfg, err := platform.LoadConfig()
	if err != nil || strings.Join(cfg.Products, "|") != "hrm|sales" {
		t.Fatalf("Products = %q, err = %v", cfg.Products, err)
	}
}

func TestLoadConfigTrustedProxies(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("ENCRYPTION_KEYS", "1:"+key(1))
	t.Setenv("TRUSTED_PROXIES", "10.0.0.0/8, 172.16.0.1/32")
	cfg, err := platform.LoadConfig()
	if err != nil || len(cfg.TrustedProxies) != 2 || cfg.TrustedProxies[1].String() != "172.16.0.1/32" {
		t.Fatalf("cfg = %+v, err = %v", cfg.TrustedProxies, err)
	}
}
