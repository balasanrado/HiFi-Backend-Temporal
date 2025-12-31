package master

import (
	"go.temporal.io/sdk/worker"
	"gorm.io/gorm"
)

func Register(w worker.Worker, db *gorm.DB) {

	act := &MasterActivity{DB: db}

	w.RegisterWorkflow(MasterWorkflow)
	w.RegisterActivity(act)
}
