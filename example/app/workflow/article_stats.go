package workflow

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	wf "go.temporal.io/sdk/workflow"

	"platform-lab/example/activities"
	"platform-lab/example/app/query"
	tmpl "platform-lab/pkg/temporal"
)

func ArticleStatsWorkflow(ctx wf.Context, articleID string) error {
	logger := wf.GetLogger(ctx)
	status := "waiting"
	boosted := false

	// Query — check workflow status from outside.
	_ = wf.SetQueryHandler(ctx, "status", func() (string, error) {
		return status, nil
	})

	// Timer — 30 min delay.
	timerCtx, cancelTimer := wf.WithCancel(ctx)
	timerFuture := wf.NewTimer(timerCtx, 30*time.Minute)

	// Signal channels.
	boostCh := wf.GetSignalChannel(ctx, "boost")
	cancelCh := wf.GetSignalChannel(ctx, "cancel")

	// Selector — multiplex timer + signals.
	sel := wf.NewSelector(ctx)
	cancelled := false

	sel.AddFuture(timerFuture, func(f wf.Future) {
		if err := f.Get(ctx, nil); err == nil {
			logger.Info("timer fired, collecting stats")
			status = "collecting"
		}
	})

	sel.AddReceive(boostCh, func(ch wf.ReceiveChannel, more bool) {
		ch.Receive(ctx, nil)
		logger.Info("boost signal received")
		boosted = true
		status = "collecting"
		cancelTimer()
	})

	sel.AddReceive(cancelCh, func(ch wf.ReceiveChannel, more bool) {
		ch.Receive(ctx, nil)
		cancelled = true
		status = "cancelled"
		cancelTimer()
	})

	sel.Select(ctx)

	if cancelled {
		return fmt.Errorf("workflow cancelled by signal")
	}

	// Activity — collect stats via CQRS query handler.
	actCtx := wf.WithActivityOptions(ctx, tmpl.DefaultActivityOptions())
	var acts *activities.ArticleActivities

	var stats query.ArticleStats
	err := wf.ExecuteActivity(actCtx, acts.CollectStats, query.GetArticleStats{
		ArticleID: uuid.MustParse(articleID),
		Boosted:   boosted,
	}).Get(ctx, &stats)
	if err != nil {
		return fmt.Errorf("collect stats: %w", err)
	}

	// Activity — print stats.
	status = "printing"
	if err := wf.ExecuteActivity(actCtx, acts.PrintStats, stats).Get(ctx, nil); err != nil {
		return fmt.Errorf("print stats: %w", err)
	}

	status = "done"
	return nil
}