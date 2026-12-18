package task

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// State represents the lifecycle state of a persisted task.
type State string

const (
	StatePending State = "pending"
	StateRunning State = "running"
	StateDone    State = "done"
	StateFailed  State = "failed"
)

// HandlerFunc executes a task of a registered type and returns an optional result payload.
type HandlerFunc func(ctx context.Context, t *Task) (any, error)

// JSONText stores raw JSON as text in SQLite while marshaling as a JSON value in HTTP responses.
type JSONText json.RawMessage

func (j JSONText) Value() (driver.Value, error) {
	if len(j) == 0 {
		return nil, nil
	}
	return string(j), nil
}

func (j *JSONText) Scan(src any) error {
	if src == nil {
		*j = nil
		return nil
	}
	switch v := src.(type) {
	case string:
		*j = JSONText(v)
	case []byte:
		*j = append((*j)[:0], v...)
	default:
		return fmt.Errorf("unsupported JSONText scan type %T", src)
	}
	return nil
}

func (j JSONText) MarshalJSON() ([]byte, error) {
	if len(j) == 0 {
		return []byte("null"), nil
	}
	return json.RawMessage(j).MarshalJSON()
}

func (j *JSONText) UnmarshalJSON(data []byte) error {
	*j = append((*j)[:0], data...)
	return nil
}

// MarshalJSONText encodes v into JSONText.
func MarshalJSONText(v any) JSONText {
	if v == nil {
		return nil
	}
	b, _ := json.Marshal(v)
	return JSONText(b)
}

// Task is a generic persisted background job record.
type Task struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ParentID  *uint     `gorm:"index" json:"parent_id,omitempty"`
	TaskType  string    `gorm:"size:32;index;not null" json:"task_type"`
	State     State     `gorm:"size:16;index;not null" json:"state"`
	Payload   JSONText  `gorm:"type:text" json:"payload,omitempty"`
	Result    JSONText  `gorm:"type:text" json:"result,omitempty"`
	Error     string    `gorm:"size:512" json:"error,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ListFilter filters tasks returned by Repository.List and Service.List.
type ListFilter struct {
	ParentID  *uint
	TopLevel  bool
	TaskType  string
	State     string
	AwardName string
}
