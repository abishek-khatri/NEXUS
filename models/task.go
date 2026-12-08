package models

type Task struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Priority string `json:"priority"`
}

// MarkDone changes the task's status to done.
func (t *Task) MarkDone() {
	t.Status = StatusDone
}

// Rename changes the task's title.
func (t *Task) Rename(newTitle string) {
	t.Title = newTitle
}
