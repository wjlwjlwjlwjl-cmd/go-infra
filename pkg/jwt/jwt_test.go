package jwt

import (
	"go-infra/pkg/constants"
	"testing"
)

func TestJWT(t *testing.T) {
	token_admin, err := NewToken("1234567890", constants.ADMIN)
	if err != nil {
		t.Fatalf("NewToken for admin failed: %v", err)
	}
	t.Logf("NewToken for admin: %s", token_admin)

	token_user, err := NewToken("1234567890", constants.USER)
	if err != nil {
		t.Fatalf("NewToken for user failed: %v", err)
	}
	t.Logf("NewToken for user: %s", token_user)

	userId, err := GetUserIdFromJWT(token_admin)
	if err != nil {
		t.Fatalf("GetUserIdFromJWT for admin failed: %v", err)
	}
	t.Logf("GetUserIdFromJWT for admin: %s", userId)

	role, err := GetRoleFromJWT(token_admin)
	if err != nil {
		t.Fatalf("GetRoleFromJWT for admin failed: %v", err)
	}
	t.Logf("GetRoleFromJWT for admin: %s", role)

	userId, err = GetUserIdFromJWT(token_user)
	if err != nil {
		t.Fatalf("GetUserIdFromJWT for user failed: %v", err)
	}
	t.Logf("GetUserIdFromJWT for user: %s", userId)

	role, err = GetRoleFromJWT(token_user)
	if err != nil {
		t.Fatalf("GetRoleFromJWT for user failed: %v", err)
	}
	t.Logf("GetRoleFromJWT for user: %s", role)
}
