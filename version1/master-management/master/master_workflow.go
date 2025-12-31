package master

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func MasterWorkflow(
	ctx workflow.Context,
	masterID uint,
	scheduleTime time.Time,
) error {

	// 1️⃣ Sleep until schedule time
	wait := scheduleTime.Sub(workflow.Now(ctx))
	if wait > 0 {
		workflow.Sleep(ctx, wait)
	}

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

	// 3️⃣ Execute activity
	return workflow.ExecuteActivity(
		ctx,
		"ProcessMaster",
		masterID,
	).Get(ctx, nil)
}
