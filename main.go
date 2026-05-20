package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/gundamdouble00/blog-aggregator/internal/config"
	"github.com/gundamdouble00/blog-aggregator/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error when reading config file: %v", err)
	}

	newState := new(state)
	newState.cfg = &cfg
	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		log.Fatalf("error when opening database: %v", err)
	}
	dbQueries := database.New(db)
	newState.db = dbQueries

	cmds := new(commands)
	cmds.cmds = make(map[string]func(*state, command) error)
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", handlerBrowse)

	cliArgs := os.Args

	if len(cliArgs) < 2 {
		log.Fatal("not enough arguments")
	}

	err = cmds.run(newState, command{
		name: cliArgs[1],
		args: cliArgs[2:],
	})
	if err != nil {
		log.Fatal(err)
	}
}
