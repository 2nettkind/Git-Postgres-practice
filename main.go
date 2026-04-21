package main

import (
	"DB_Connection/feature_postgress/simple_connection"
	"DB_Connection/feature_postgress/simple_sql"
	"context"
	"fmt"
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

	// if err := simple_sql.UpdateRow(ctx, conn); err != nil {
	// 	panic(err)
	// }

	// if err := simple_sql.DeleteRow(ctx, conn); err != nil {
	// 	panic(err)
	// }

	rows, err := simple_sql.SelectRows(ctx, conn)
	
	if err != nil {
		panic(err)
	}

	fmt.Println("Data was successfully loaded in table!")
	simple_sql.PrintData(rows)
}
