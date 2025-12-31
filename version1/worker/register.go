package worker

import (
	"go.temporal.io/sdk/worker"
	"gorm.io/gorm"

	master "hifi-backend-temporal/version1/master-management/master"
)

func RegisterAll(w worker.Worker, db *gorm.DB) {

	master.Register(w, db)

}
