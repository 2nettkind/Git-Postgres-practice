package main

import (
	"DB_Connection/feature_postgress/simple_connection"
	"DB_Connection/feature_postgress/simple_sql"
	"context"
	"fmt"
	"time"
)

func main() {
	ctx := context.Background()
	conn, err := simple_connection.CreateConnection(ctx)

	if err != nil {
		panic(err)
	}

	if err := simple_sql.CreateTable(ctx, conn); err != nil {
		panic(err)
	}

	// if err := simple_sql.InsertRow(
	// 	ctx,
	// 	conn,
	// 	"Game",
	// 	"download new rpg game",
	// 	true,
	// 	time.Now()); err != nil {
	// 	panic(err)
	// }

	// if err := simple_sql.DeleteRow(ctx, conn); err != nil {
	// 	panic(err)
	// }

	tasks, err := simple_sql.SelectRows(ctx, conn)
	if err != nil {
		panic(err)
	}

	simple_sql.PrintData(tasks)

	for _, task := range tasks {
		if task.ID == 1 {
			task.Title = "Touch Grass"
			task.Description = "pls do it"
			task.Completed = true
			now := time.Now()
			task.CompletedAt = &now

			if err := simple_sql.UpdateTask(ctx, conn, task); err != nil {
				panic(err)
			}

			break
		}
	}

	fmt.Println("Data was successfully loaded in table!")
}
