package security

import "testing"

func TestPGPRoundTrip(t *testing.T) {
	enc := PGPEncrypt("4111111111111111", "key")
	dec, ok := PGPDecrypt(enc)
	if !ok || dec != "4111111111111111" {
		t.Fatalf("decrypt failed: %v %s", ok, dec)
	}
}

func TestHMAC(t *testing.T) {
	h1 := HMACSHA256("a", "s")
	h2 := HMACSHA256("a", "s")
	if h1 != h2 {
		t.Fatal("hmac mismatch")
	}
}
