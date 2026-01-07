package encounter

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func AutoCompleteEncounterWorkflow(
	ctx workflow.Context,
	encounterId uint,
) error {

	// Workflow-safe sleep
	workflow.Sleep(ctx, 2*time.Minute)

	// 2️⃣ REQUIRED ActivityOptions
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute * 5, // ✅ REQUIRED
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval: time.Second * 5,
			MaximumInterval: time.Minute,
			MaximumAttempts: 3,
		},
	}

	ctx = workflow.WithActivityOptions(ctx, ao)

	return workflow.ExecuteActivity(
		ctx,
		"UpdateEncounterStatusToCompleted",
		encounterId,
	).Get(ctx, nil)
}
