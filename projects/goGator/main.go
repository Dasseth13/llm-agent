package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/Dasseth13/goGator/internal/config"
	"github.com/Dasseth13/goGator/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {
	cfg, err := config.ReadConfig()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	dbURL := cfg.DbURL
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

	//creates state object based on config
	st := state{cfg: &cfg, db: database.New(db)}

	//initalizes commands object with a map then registers the login
	cmds := commands{cmds: make(map[string]func(*state, command) error)}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerGetUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerFeed))
	cmds.register("feeds", handlerGetFeed)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	//throws error if there are not enough arguments
	if len(os.Args) < 2 {
		log.Fatalf("not enough arguments")
	}

	commandName := os.Args[1]
	commandArgs := os.Args[2:]

	command := command{name: commandName, args: commandArgs}

	err = cmds.run(&st, command)
	if err != nil {
		log.Fatalf("error running command: %v", err)
	}

}
