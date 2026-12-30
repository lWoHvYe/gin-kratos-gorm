package config

import (
	"strings"
	"testing"
)

const validTestJWTSecret = "0123456789abcdef0123456789abcdef"

// setValidNonDevPaymentEnv prepares a non-dev configuration that passes every
// existing security check. The provider gate must reject the payment-capable
// services only after those checks pass.
func setValidNonDevPaymentEnv(t *testing.T, env string) {
	t.Helper()
	clearConfigEnv(t)
	t.Setenv("APP_ENV", env)
	t.Setenv("JWT_SECRET", validTestJWTSecret)
	t.Setenv("PAYMENT_SECRET", "callback-secret")
	t.Setenv("SECKILL_TOKEN_SECRET", "fedcba9876543210fedcba9876543210")
	t.Setenv("PAYMENT_MOCK_ENABLED", "false")
}

func TestPaymentProductionNonDevFailsClosed(t *testing.T) {
	for _, env := range []string{"production", "staging"} {
		for _, service := range []string{"payment", "gateway", "seckill"} {
			t.Run(env+"/"+service, func(t *testing.T) {
				setValidNonDevPaymentEnv(t, env)
				_, err := Load(service)
				if err == nil {
					t.Fatalf("Load(%q) succeeded in APP_ENV=%s; want fail-closed provider error", service, env)
				}
				for _, want := range []string{
					"no production payment provider",
					service,
					"APP_ENV=" + env,
					"mock payments are dev-only",
				} {
					if !strings.Contains(err.Error(), want) {
						t.Fatalf("Load(%q) error = %q; want %q", service, err, want)
					}
				}
			})
		}
	}
}

func TestPaymentProductionGatePreservesExistingSecurityErrors(t *testing.T) {
	for _, service := range []string{"payment", "gateway", "seckill"} {
		t.Run("mock-flag/"+service, func(t *testing.T) {
			setValidNonDevPaymentEnv(t, "production")
			t.Setenv("PAYMENT_MOCK_ENABLED", "true")
			_, err := Load(service)
			if err == nil || !strings.Contains(err.Error(), "PAYMENT_MOCK_ENABLED") {
				t.Fatalf("Load(%q) error = %v; want existing PAYMENT_MOCK_ENABLED error", service, err)
			}
			if strings.Contains(err.Error(), "no production payment provider") {
				t.Fatalf("Load(%q) provider gate masked existing mock-flag error: %v", service, err)
			}
		})
	}

	t.Run("payment-secret", func(t *testing.T) {
		setValidNonDevPaymentEnv(t, "production")
		t.Setenv("PAYMENT_SECRET", "")
		_, err := Load("payment")
		if err == nil || !strings.Contains(err.Error(), "PAYMENT_SECRET") {
			t.Fatalf("Load(payment) error = %v; want existing PAYMENT_SECRET error", err)
		}
		if strings.Contains(err.Error(), "no production payment provider") {
			t.Fatalf("Load(payment) provider gate masked existing secret error: %v", err)
		}
	})

	t.Run("seckill-token-secret", func(t *testing.T) {
		setValidNonDevPaymentEnv(t, "production")
		t.Setenv("SECKILL_TOKEN_SECRET", "")
		_, err := Load("seckill")
		if err == nil || !strings.Contains(err.Error(), "SECKILL_TOKEN_SECRET") {
			t.Fatalf("Load(seckill) error = %v; want existing SECKILL_TOKEN_SECRET error", err)
		}
		if strings.Contains(err.Error(), "no production payment provider") {
			t.Fatalf("Load(seckill) provider gate masked existing secret error: %v", err)
		}
	})
}

func TestPaymentProductionGateScopedToPaymentServices(t *testing.T) {
	setValidNonDevPaymentEnv(t, "production")
	if _, err := Load("order"); err != nil {
		t.Fatalf("non-payment production service order rejected: %v", err)
	}
}

func TestPaymentProductionDevKeepsMock(t *testing.T) {
	for _, service := range []string{"payment", "gateway", "seckill"} {
		t.Run(service, func(t *testing.T) {
			clearConfigEnv(t)
			c, err := Load(service)
			if err != nil {
				t.Fatalf("Load(%q) in dev failed: %v", service, err)
			}
			if !c.PaymentMockEnabled {
				t.Fatalf("Load(%q) in dev disabled mock payments", service)
			}
		})
	}
}

func TestPaymentProductionGateIgnoresProviderChannelBypass(t *testing.T) {
	for _, service := range []string{"payment", "gateway", "seckill"} {
		t.Run(service, func(t *testing.T) {
			setValidNonDevPaymentEnv(t, "production")
			t.Setenv("PAYMENT_PROVIDER", "mock")
			t.Setenv("PAYMENT_CHANNEL", "mock")
			_, err := Load(service)
			if err == nil || !strings.Contains(err.Error(), "no production payment provider") {
				t.Fatalf("Load(%q) error = %v; want fail-closed provider gate", service, err)
			}
		})
	}
}

// validStartupConfig returns a configuration that passes the existing
// production security checks. Tests may then alter only the overlay label or
// the service-scoped secret to exercise the startup validation seam.
func validStartupConfig(service string) *Config {
	return &Config{
		Service:            service,
		Env:                "production",
		JWTSecret:          validTestJWTSecret,
		PaymentMockEnabled: false,
		PaymentSecret:      "callback-secret",
		SeckillTokenSecret: "fedcba9876543210fedcba9876543210",
	}
}

func TestPaymentProductionGateIgnoresEtcdServiceLabel(t *testing.T) {
	for _, service := range []string{"payment", "gateway", "seckill"} {
		t.Run(service, func(t *testing.T) {
			c := validStartupConfig(service)
			label := "order"
			if err := applyEtcd(c, &etcdFile{Service: &label}); err != nil {
				t.Fatalf("applyEtcd: %v", err)
			}
			if c.Service != label {
				t.Fatalf("Config.Service = %q; want overlay label %q", c.Service, label)
			}
			err := c.validateStartup(service)
			if err == nil || !strings.Contains(err.Error(), "no production payment provider") {
				t.Fatalf("validateStartup(%q) error = %v; want provider gate", service, err)
			}
			if !strings.Contains(err.Error(), "for "+service+" in APP_ENV=production") {
				t.Fatalf("validateStartup(%q) error = %v; want immutable entrypoint identity", service, err)
			}
		})
	}
}

func TestPaymentProductionEtcdLabelDoesNotBypassExistingSecretScopes(t *testing.T) {
	t.Run("payment-secret", func(t *testing.T) {
		c := validStartupConfig("payment")
		c.PaymentSecret = ""
		label := "order"
		if err := applyEtcd(c, &etcdFile{Service: &label}); err != nil {
			t.Fatalf("applyEtcd: %v", err)
		}
		err := c.validateStartup("payment")
		if err == nil || !strings.Contains(err.Error(), "PAYMENT_SECRET") {
			t.Fatalf("error = %v; want existing PAYMENT_SECRET scope check", err)
		}
		if strings.Contains(err.Error(), "no production payment provider") {
			t.Fatalf("provider gate masked PAYMENT_SECRET error: %v", err)
		}
	})

	t.Run("seckill-token-secret", func(t *testing.T) {
		c := validStartupConfig("seckill")
		c.SeckillTokenSecret = ""
		label := "order"
		if err := applyEtcd(c, &etcdFile{Service: &label}); err != nil {
			t.Fatalf("applyEtcd: %v", err)
		}
		err := c.validateStartup("seckill")
		if err == nil || !strings.Contains(err.Error(), "SECKILL_TOKEN_SECRET") {
			t.Fatalf("error = %v; want existing SECKILL_TOKEN_SECRET scope check", err)
		}
		if strings.Contains(err.Error(), "no production payment provider") {
			t.Fatalf("provider gate masked SECKILL_TOKEN_SECRET error: %v", err)
		}
	})
}
