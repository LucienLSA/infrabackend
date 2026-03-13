package aggregate

import (
	"context"
	"encoding/json"
	"time"

	dbatch "aidoc-backend/internal/domain/batchinstall"
	ddcgm "aidoc-backend/internal/domain/dcgm"
	dgpuburn "aidoc-backend/internal/domain/gpu/gpuburn"
	dgpustress "aidoc-backend/internal/domain/gpu/gpustress"
	dsw "aidoc-backend/internal/domain/software/softwareinstall"
	tasksrepo "aidoc-backend/internal/repo/tasks"
)

type Aggregation struct {
	Schema   string           `json:"schema"`
	TaskID   string           `json:"task_id"`
	Type     string           `json:"type"`
	TestType string           `json:"test_type,omitempty"`
	Summary  map[string]any   `json:"summary"`
	Items    []map[string]any `json:"items"`
}

func NewAggregation(taskID, typ, testType string) *Aggregation {
	return &Aggregation{Schema: "aggregation.v1", TaskID: taskID, Type: typ, TestType: testType, Summary: map[string]any{}, Items: []map[string]any{}}
}

func (a *Aggregation) AddItem(item map[string]any) { a.Items = append(a.Items, item) }

func (a *Aggregation) SetSummary(summary map[string]any) { a.Summary = summary }

func (a *Aggregation) JSON() (string, error) {
	b, err := json.Marshal(a)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func AggregateSoftware(task dsw.Task) *Aggregation {
	a := NewAggregation(task.TaskID, "software_install", "")
	completed := 0
	failed := 0
	for _, r := range task.Results {
		if r.Status == "success" || r.Status == "completed" {
			completed++
		}
		if r.Status == "failed" {
			failed++
		}
		item := map[string]any{
			"server_ip":  r.ServerIP,
			"status":     r.Status,
			"message":    r.Message,
			"start_time": r.Start,
			"end_time":   r.End,
			"duration":   r.Duration,
			"remote_log": "/tmp/aidoc/software/install.log",
		}
		a.AddItem(item)
	}
	a.SetSummary(map[string]any{"total": len(task.Results), "completed": completed, "failed": failed})
	return a
}

func AggregateGPUBurn(test dgpuburn.Test) *Aggregation {
	a := NewAggregation(test.TestID, "gpu_burn", "")
	for _, r := range test.Results {
		item := map[string]any{
			"server_ip":  r.ServerIP,
			"gpu_id":     r.GPUID,
			"status":     r.Status,
			"start_time": r.StartTime,
			"end_time":   r.EndTime,
			"duration":   r.Duration,
			"remote_log": "/tmp/aidoc/gpu_burn/burn.log",
			"metrics": map[string]any{
				"gflops":      r.GFLOPS,
				"memory_used": r.MemoryUsed,
				"temperature": r.Temperature,
				"power_usage": r.PowerUsage,
			},
			"error": r.Error,
		}
		a.AddItem(item)
	}
	a.SetSummary(map[string]any{"total": len(test.Results), "success": test.SuccessfulServers, "failed": test.FailedServers})
	return a
}

func AggregateGPUStress(test dgpustress.Test) *Aggregation {
	a := NewAggregation(test.TestID, "gpu_stress", test.TestType)
	completed := 0
	failed := 0
	for _, r := range test.Results {
		if r.Status == "completed" {
			completed++
		}
		if r.Status == "failed" {
			failed++
		}
		item := map[string]any{
			"server_ip":  r.ServerIP,
			"status":     r.Status,
			"message":    r.Message,
			"log_path":   r.LogPath,
			"remote_log": "/tmp/aidoc/gpu_stress/stress.log",
		}
		a.AddItem(item)
	}
	a.SetSummary(map[string]any{"total": len(test.Results), "completed": completed, "failed": failed})
	return a
}

func AggregateDCGM(test ddcgm.Test) *Aggregation {
	a := NewAggregation(test.TestID, "dcgm", test.Request.TestType)
	completed := 0
	failed := 0
	for _, r := range test.Results {
		if r.Status == "completed" {
			completed++
		}
		if r.Status == "failed" {
			failed++
		}
		item := map[string]any{
			"server_ip":  r.ServerIP,
			"status":     r.Status,
			"message":    r.Message,
			"start_time": r.Start,
			"end_time":   r.End,
			"duration":   r.Duration,
			"log_path":   r.LogPath,
		}
		a.AddItem(item)
	}
	a.SetSummary(map[string]any{"total": len(test.Results), "completed": completed, "failed": failed, "duration_secs": test.Request.Duration})
	return a
}

func AggregateBatchInstall(task dbatch.BatchInstallResponse) *Aggregation {
	a := NewAggregation(task.TaskID, "batch_install", "")
	for _, t := range task.Targets {
		item := map[string]any{
			"server_ip":  t.IP,
			"status":     t.Status,
			"message":    t.Message,
			"start_time": t.StartTime,
			"end_time":   t.EndTime,
			"progress":   t.Progress,
		}
		a.AddItem(item)
	}
	a.SetSummary(map[string]any{"total": len(task.Targets), "completed": task.Completed, "failed": task.Failed})
	return a
}

func WriteResult(ctx context.Context, repo *tasksrepo.Repository, taskID string, status string, completedAt time.Time, agg *Aggregation) error {
	s, err := agg.JSON()
	if err != nil {
		return err
	}
	t := completedAt
	return repo.UpdateFields(ctx, taskID, map[string]any{"status": status, "completed_at": &t, "result": s})
}

func AggregateGeneric(taskID string, targets []tasksrepo.TaskTarget) *Aggregation {
	a := NewAggregation(taskID, "generic_exec", "")
	completed := 0
	failed := 0
	for _, r := range targets {
		if r.Status == "completed" || r.Status == "success" {
			completed++
		}
		if r.Status == "failed" {
			failed++
		}
		item := map[string]any{
			"server_ip":  r.ServerIP,
			"status":     r.Status,
			"message":    r.Message,
			"start_time": r.StartedAt,
			"end_time":   r.EndedAt,
			"duration":   r.Duration,
			"error":      r.LastError,
		}
		a.AddItem(item)
	}
	a.SetSummary(map[string]any{"total": len(targets), "completed": completed, "failed": failed})
	return a
}
