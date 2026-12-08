package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/eschalburg/gator/internal/config"
	"github.com/eschalburg/gator/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Println("Error reading config:", err)
		return
	}
	db, err := sql.Open("postgres", cfg.DBUrl)
	if err != nil {
		fmt.Println("Error connecting to database:", err)
		return
	}
	defer db.Close()

	s := &state{cfg: cfg, db: database.New(db)}

	registerCommands()

	allArgs := os.Args
	if len(allArgs) < 2 {
		fmt.Println("Usage: gator <command> [args...]")
		os.Exit(1)
	}

	cmd := allArgs[1]
	args := allArgs[2:]
	err = (*cmds).run(s, command{name: cmd, args: args})
	if err != nil {
		fmt.Println("Error running command:", err)
		os.Exit(1)
	}
}