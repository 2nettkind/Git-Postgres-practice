package simple_sql

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type Task struct {
	Title     string
	Completed bool
	CreatedAt time.Time
}

func SelectRows(ctx context.Context, conn *pgx.Conn) ([]Task, error) {
	sqlQuery := `
	SELECT title, completed, created_at 
	FROM public.tasks
	ORDER BY id DESC

	LIMIT $1 OFFSET $2
	`
	rows, err := conn.Query(ctx, sqlQuery, 2, 2)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var tasks []Task

	for rows.Next() {
		var t Task

		err := rows.Scan(&t.Title, &t.Completed, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	return tasks, nil
}

func PrintData(t []Task) {
	for i := range t {
		fmt.Println(t[i])
	}
}
