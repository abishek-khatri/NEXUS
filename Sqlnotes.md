# NEXUS: operations as SQL

| NEXUS action  | Go function today | SQL |
|---------------|-------------------|-----|
| Create task   | CreateTask        | INSERT INTO tasks (title, priority) VALUES ($1, $2) RETURNING id; |
| View all      | viewTasks         | SELECT id, title, status, priority FROM tasks ORDER BY id; |
| Search        | SearchTasks       | SELECT id, title, status, priority FROM tasks WHERE title ILIKE '%' \|\| $1 \|\| '%' ORDER BY id; |
| Mark done     | MarkTaskDone      | UPDATE tasks SET status = 'done' WHERE id = $1; |
| Rename        | RenameTasks       | UPDATE tasks SET title = $1 WHERE id = $2; |
| Delete        | DeleteTask        | DELETE FROM tasks WHERE id = $1; |
| Count pending | CountPending      | SELECT COUNT(*) FROM tasks WHERE status = 'pending'; |

`$1`, `$2` are placeholders. Go will fill them with real values when it runs the query.
![alt text](image.png)