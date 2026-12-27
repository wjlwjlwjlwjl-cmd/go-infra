package bcrypt

import (
	"testing"
)

func TestSaltedPassword(t *testing.T) {
	password := "123456"
	hashedPassword, err := GenerateSaltedPassword(password)
	if err != nil {
		t.Fatalf("GenerateSaltedPassword failed: %v", err)
	}
	t.Logf("hashedPassword: %s", hashedPassword)

	ok, err := CompareSaltedPassword(password, hashedPassword)
	if err != nil {
		t.Fatalf("CompareSaltedPassword failed: %v", err)
	}
	t.Logf("ok: %v", ok)
}