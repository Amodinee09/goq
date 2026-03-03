package queue

import (
	"errors"
	"fmt"
	"time"
)

// type Status string

// const (
// 	Statuspending Status = "Pending"
// 	Statusrunning Status = "Running"
// 	StatusDone    Status = "Done"
// 	StatusFailed  Status = "Failed"
// )

var jobCounter int

type Job struct {
	ID        string
	Name      string
	Command   string
	Status    string
	CreatedAt time.Time
}

func NewJob(n string, c string) (*Job, error) {
	if n == "" {
		return nil, errors.New("Job Name should exist")
	}
	if c == "" {
		return nil, errors.New("Job commands should be entered")
	}
	jobCounter++
	j := &Job{
		ID:        fmt.Sprintf("job-%d", jobCounter),
		Name:      n,
		Command:   c,
		Status:    "pending",
		CreatedAt: time.Now(),
	}
	return j, nil
}

func (j *Job) MarkRunning() {
	j.Status = "running"
}
func (j *Job) MarkDone() {
	j.Status = "done"
}
func (j *Job) MarkFailed() {
	j.Status = "failed"
}
