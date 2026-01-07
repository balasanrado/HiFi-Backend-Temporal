package main

import (
	"log"

	"hifi-backend-temporal/database"
	"hifi-backend-temporal/version1/worker"

	"go.temporal.io/sdk/client"
	tworker "go.temporal.io/sdk/worker"
)

func main() {

	db := database.ConnectDB()

	c, err := client.Dial(client.Options{})
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	w := tworker.New(c, "DEFAULT_TASK_QUEUE", tworker.Options{})

	// 🔥 ONE LINE TO REGISTER EVERYTHING
	worker.RegisterAll(w, db)

	log.Println("🚀 Temporal worker started")
	w.Run(tworker.InterruptCh())
}
