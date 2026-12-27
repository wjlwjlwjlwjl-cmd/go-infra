package postgres

import (
	"testing"
)

func TestPostgresClient_Init(t *testing.T) {
	psql_cli := PostgresClient{}
	err := psql_cli.Init("localhost", "postgres", "123", "postgres", 5432, false)
	if err != nil {
		t.Fatalf("init pg cli fail: %v", err)
	}
	t.Logf("init pg cli success")
}
