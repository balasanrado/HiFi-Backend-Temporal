package encounter

import (
	"go.temporal.io/sdk/worker"
	"gorm.io/gorm"
)

func Register(w worker.Worker, db *gorm.DB) {

	act := &EncounterActivity{DB: db}

	w.RegisterWorkflow(AutoCompleteEncounterWorkflow)
	w.RegisterActivity(act)
}
