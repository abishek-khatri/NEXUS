package models

type Task struct {
	ID       int
	Title    string
	Status   string
	Priority string
}

// MarkDone changes the task's status to "done".
func (t *Task) MarkDone() {
	t.Status = "done"
}

// Rename changes the task's title.
func (t *Task) Rename(newTitle string) {
	t.Title = newTitle
}
