package crawler

import "time"

// TaskState represents the lifecycle state of a crawl task.
type TaskState string

const (
	StatePending TaskState = "pending"
	StateRunning TaskState = "running"
	StateDone    TaskState = "done"
	StateFailed  TaskState = "failed"
)

// TaskInfo holds status and summary for a background crawl task.
type TaskInfo struct {
	ID        string    `json:"id"`
	Target    string    `json:"target"`
	State     TaskState `json:"state"`
	Imported  int       `json:"imported"`
	Error     string    `json:"error,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TriggerRequest is the optional payload to override the default Golden Globe URL.
type TriggerRequest struct {
	URL string `json:"url"`
}
