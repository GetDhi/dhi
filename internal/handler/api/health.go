package api

import (
	"net/http"
	"sync"
	"time"

	"dhi/internal/respond"
)

type RuntimeStatus struct {
	ScheduledPublishing struct {
		Enabled      bool   `json:"enabled"`
		PollInterval string `json:"poll_interval"`
		Status       string `json:"status"`
	} `json:"scheduled_publishing"`
	ScheduledFlows struct {
		Enabled      bool   `json:"enabled"`
		PollInterval string `json:"poll_interval"`
		Status       string `json:"status"`
	} `json:"scheduled_flows"`
	ScheduledNewsletters struct {
		Enabled      bool   `json:"enabled"`
		PollInterval string `json:"poll_interval"`
		Status       string `json:"status"`
	} `json:"scheduled_newsletters"`
}

var (
	runtimeStatusMu sync.RWMutex
	runtimeStatus   = defaultRuntimeStatus()
)

func defaultRuntimeStatus() RuntimeStatus {
	var status RuntimeStatus
	status.ScheduledPublishing.Enabled = false
	status.ScheduledPublishing.PollInterval = "1m"
	status.ScheduledPublishing.Status = "starting"
	status.ScheduledFlows.Enabled = false
	status.ScheduledFlows.PollInterval = "1m"
	status.ScheduledFlows.Status = "starting"
	status.ScheduledNewsletters.Enabled = false
	status.ScheduledNewsletters.PollInterval = "1m"
	status.ScheduledNewsletters.Status = "starting"
	return status
}

func CurrentRuntimeStatus() RuntimeStatus {
	runtimeStatusMu.RLock()
	defer runtimeStatusMu.RUnlock()
	return runtimeStatus
}

func MarkScheduledPublishingRuntime(enabled bool, pollInterval time.Duration, status string) {
	runtimeStatusMu.Lock()
	defer runtimeStatusMu.Unlock()
	runtimeStatus.ScheduledPublishing.Enabled = enabled
	runtimeStatus.ScheduledPublishing.PollInterval = pollInterval.String()
	runtimeStatus.ScheduledPublishing.Status = status
}

func MarkScheduledFlowsRuntime(enabled bool, pollInterval time.Duration, status string) {
	runtimeStatusMu.Lock()
	defer runtimeStatusMu.Unlock()
	runtimeStatus.ScheduledFlows.Enabled = enabled
	runtimeStatus.ScheduledFlows.PollInterval = pollInterval.String()
	runtimeStatus.ScheduledFlows.Status = status
}

func MarkScheduledNewslettersRuntime(enabled bool, pollInterval time.Duration, status string) {
	runtimeStatusMu.Lock()
	defer runtimeStatusMu.Unlock()
	runtimeStatus.ScheduledNewsletters.Enabled = enabled
	runtimeStatus.ScheduledNewsletters.PollInterval = pollInterval.String()
	runtimeStatus.ScheduledNewsletters.Status = status
}

func Runtime(w http.ResponseWriter, r *http.Request) {
	respond.JSON(w, http.StatusOK, map[string]any{
		"runtime": CurrentRuntimeStatus(),
	})
}

func Health(w http.ResponseWriter, r *http.Request) {
	respond.JSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}
