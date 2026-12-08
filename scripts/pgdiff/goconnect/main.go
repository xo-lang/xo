// The Go side of the Postgres connect differential (task #1719): the
// outcome of one connection string, and the startup parameters the server
// sees. "fail" for a refused connection (its text is not compared: the
// drivers word it differently), else "ok" and the values of SHOW
// application_name and SHOW search_path.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()
	c, err := pgx.Connect(ctx, os.Args[1])
	if err != nil {
		fmt.Println("fail")
		return
	}
	defer c.Close(ctx)
	fmt.Println("ok")
	var app, path string
	if err := c.QueryRow(ctx, "SHOW application_name").Scan(&app); err != nil {
		fmt.Println("app=show error")
	} else {
		fmt.Printf("app=%s\n", app)
	}
	if err := c.QueryRow(ctx, "SHOW search_path").Scan(&path); err != nil {
		fmt.Println("path=show error")
	} else {
		fmt.Printf("path=%s\n", path)
	}
}
