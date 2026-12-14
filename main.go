package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/hamstersnore/blog-aggregator/internal/config"
	"github.com/hamstersnore/blog-aggregator/internal/database"
	_ "github.com/lib/pq"
)

func main() {
	c, err := config.Read()
	if err != nil {
		fmt.Println(err)
		os.Exit(100)
	}

	dbURL := c.DbUrl
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Printf("Error opening database. Error: %s", err.Error())
	}

	s := state{}
	s.config = &c
	s.db = database.New(db)

	commands := commands{}
	commands.content = make(map[string]func(*state, command) error)

	commands.register("login", handlerLogin)
	commands.register("register", handlerRegister)
	commands.register("reset", handlerReset)
	commands.register("users", handlerListUsers)
	commands.register("agg", handlerAgg)
	commands.register("addfeed", handlerAddFeed)
	commands.register("feeds", handlerFeeds)
	commands.register("follow", handlerFollow)
	commands.register("following", handlerFollowing)

	fmt.Println(os.Args)

	if len(os.Args) < 2 {
		fmt.Printf("Not enough atguments were provided: %d arguments provided", len(os.Args))
		os.Exit(1)
	}

	command := command{
		name:      os.Args[1],
		arguments: os.Args[2:],
	}

	err = commands.run(&s, command)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
}

type state struct {
	config *config.Config
	db     *database.Queries
}
