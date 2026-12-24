package random

import (
	"testing"
)

func TestRandom(t *testing.T) {
	token, err := GetRandomId12()
	if err != nil {
		t.Fatalf("GetRandomId12 failed: %v", err)
	}
	t.Logf("GetRandomId12: %s", token)
	token, err = GetRandomId16()
	if err != nil {
		t.Fatalf("GetRandomId16 failed: %v", err)
	}
	t.Logf("GetRandomId16: %s", token)
}
