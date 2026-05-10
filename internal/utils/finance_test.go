package utils

import "testing"

func TestLuhn(t *testing.T) {
	n := GenerateLuhnCardNumber("400000")
	if !ValidateLuhn(n) {
		t.Fatalf("invalid luhn card generated: %s", n)
	}
}

func TestAnnuityPayment(t *testing.T) {
	v := AnnuityPayment(120000, 12, 12)
	if v <= 0 {
		t.Fatal("payment must be positive")
	}
}
