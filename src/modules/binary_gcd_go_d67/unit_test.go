package mod_binary_gcd_go_d67

import "testing"

func TestUnit_BinaryGcd(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	if got := BinaryGCD(48, 18); got != 6 {
		t.Fatalf("gcd(48,18) = %d want 6", got)
	}
	if got := BinaryGCD(18, 48); got != 6 {
		t.Fatalf("gcd(18,48) = %d want 6", got)
	}
	if got := BinaryGCD(0, 5); got != 5 {
		t.Fatalf("gcd(0,5) = %d want 5", got)
	}
	if got := BinaryGCD(5, 0); got != 5 {
		t.Fatalf("gcd(5,0) = %d want 5", got)
	}
	if got := BinaryGCD(0, 0); got != 0 {
		t.Fatalf("gcd(0,0) = %d want 0", got)
	}
	if got := BinaryGCD(17, 13); got != 1 {
		t.Fatalf("gcd(17,13) = %d want 1", got)
	}
	if got := BinaryGCD(1024, 256); got != 256 {
		t.Fatalf("gcd(1024,256) = %d want 256", got)
	}
	if got := BinaryGCD(-12, 18); got != 6 {
		t.Fatalf("gcd(-12,18) = %d want 6", got)
	}
	if got := BinaryGCD(1000000000, 750000000); got != 250000000 {
		t.Fatalf("large gcd = %d want 250000000", got)
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
