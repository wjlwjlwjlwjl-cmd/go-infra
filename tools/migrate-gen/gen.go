package main

import (
	"go-infra/pkg/postgres"
	"log"

	"go-infra/services/user-service/internel/model"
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

	if err := client.TBMigrate(model.User{}); err != nil {
		log.Fatal("migrate fail: ", err)
	}
}
