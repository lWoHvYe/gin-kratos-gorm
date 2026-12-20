package config

import (
	"os"
	"strings"
	"testing"
)

func TestSeckillReconcileRepairFlag(t *testing.T) {
	const key = "SECKILL_RECONCILE_REPAIR_ENABLED"

	t.Run("unset defaults false", func(t *testing.T) {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
		c, err := Load("seckill")
		if err != nil {
			t.Fatal(err)
		}
		if c.SeckillReconcileRepairEnabled {
			t.Fatal("SECKILL_RECONCILE_REPAIR_ENABLED must default to false")
		}
	})

	t.Run("true opts in", func(t *testing.T) {
		t.Setenv(key, "true")
		c, err := Load("seckill")
		if err != nil {
			t.Fatal(err)
		}
		if !c.SeckillReconcileRepairEnabled {
			t.Fatal("explicit true must opt in to reconciler repair")
		}
	})

	t.Run("invalid fails closed", func(t *testing.T) {
		t.Setenv(key, "not-a-bool")
		_, err := Load("seckill")
		if err == nil || !strings.Contains(err.Error(), key) {
			t.Fatalf("invalid boolean error = %v, want mention of %s", err, key)
		}
	})
}
