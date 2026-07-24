package temporal

import (
	"fmt"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

type WorkerConfig struct {
	TaskQueue string

	DeploymentName string
	BuildID        string
	UseVersioning  bool

	MaxConcurrentActivities          int
	MaxConcurrentWorkflowTasks       int
	WorkerActivitiesPerSecond        float64
	MaxConcurrentActivityTaskPollers int
	MaxConcurrentWorkflowTaskPollers int
}

type Worker struct {
	worker worker.Worker
}

func NewWorker(c *Client, cfg WorkerConfig) (*Worker, error) {
	if cfg.TaskQueue == "" {
		return nil, fmt.Errorf("temporal: task queue is required")
	}

	opts := worker.Options{}

	if cfg.UseVersioning {
		if cfg.BuildID == "" || cfg.DeploymentName == "" {
			return nil, fmt.Errorf("temporal: versioning requires DeploymentName and BuildID")
		}
		opts.DeploymentOptions = worker.DeploymentOptions{
			UseVersioning: true,
			Version: worker.WorkerDeploymentVersion{
				DeploymentName: cfg.DeploymentName,
				BuildID:        cfg.BuildID,
			},
			DefaultVersioningBehavior: workflow.VersioningBehaviorAutoUpgrade,
		}
	}

	if cfg.MaxConcurrentActivities > 0 {
		opts.MaxConcurrentActivityExecutionSize = cfg.MaxConcurrentActivities
	}
	if cfg.MaxConcurrentWorkflowTasks > 0 {
		opts.MaxConcurrentWorkflowTaskExecutionSize = cfg.MaxConcurrentWorkflowTasks
	}
	if cfg.WorkerActivitiesPerSecond > 0 {
		opts.WorkerActivitiesPerSecond = cfg.WorkerActivitiesPerSecond
	}
	if cfg.MaxConcurrentActivityTaskPollers > 0 {
		opts.MaxConcurrentActivityTaskPollers = cfg.MaxConcurrentActivityTaskPollers
	}
	if cfg.MaxConcurrentWorkflowTaskPollers > 0 {
		opts.MaxConcurrentWorkflowTaskPollers = cfg.MaxConcurrentWorkflowTaskPollers
	}

	w := worker.New(c.Client, cfg.TaskQueue, opts)
	return &Worker{worker: w}, nil
}

func (w *Worker) RegisterWorkflow(wf interface{}, opts ...workflow.RegisterOptions) {
	if len(opts) > 0 {
		w.worker.RegisterWorkflowWithOptions(wf, opts[0])
		return
	}
	w.worker.RegisterWorkflow(wf)
}

// Pass a struct pointer to register all exported methods as activities.
func (w *Worker) RegisterActivity(act interface{}, opts ...activity.RegisterOptions) {
	if len(opts) > 0 {
		w.worker.RegisterActivityWithOptions(act, opts[0])
		return
	}
	w.worker.RegisterActivity(act)
}

// Run blocks until interrupt signal or error.
func (w *Worker) Run() error {
	return w.worker.Run(worker.InterruptCh())
}

func (w *Worker) Start() error {
	return w.worker.Start()
}

func (w *Worker) Stop() {
	w.worker.Stop()
}
