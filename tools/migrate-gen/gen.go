package main

import (
	"go-infra/pkg/postgres"
	"go-infra/services/user-service/internel/user"
	"log"
)

func main() {
	client := postgres.PostgresClient{}
	err := client.Init(
		"172.18.0.1",
		"diinkikot",
		"123",
		"test_db",
		5432,
		true,
	)
	if err != nil {
		log.Fatal("init postgres client fail: ", err)
	}

	if err := client.TBMigrate(user.User{}); err != nil {
		log.Fatal("migrate fail: ", err)
	}
}
