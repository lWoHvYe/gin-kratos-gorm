package payment

import (
	"os"
	"strings"
	"testing"
)

func TestRefundCutoverPaymentScript(t *testing.T) {
	db := paymentTestDB(t)
	raw, err := os.ReadFile("../../../scripts/refund-cutover-empty-payment.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range strings.Split(string(raw), ";") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" || strings.HasPrefix(stmt, "--") {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
}

func TestNoLegacyCombinedCutoverScript(t *testing.T) {
	if _, err := os.Stat("../../../scripts/refund-cutover-empty.sql"); err == nil {
		t.Fatal("legacy cross-DB cutover script must not exist")
	}
}
