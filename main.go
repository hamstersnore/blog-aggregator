package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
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
		log.Fatal("Error opening database. Error: %s", err.Error())
	}

	s := state{}
	s.config = &c
	s.db = database.New(db)

	commands := commands{}
	commands.content = make(map[string]func(*state, command) error)

	commands.register("login", middlewareLoggedIn(handlerLogin))
	commands.register("register", handlerRegister)
	commands.register("reset", handlerReset)
	commands.register("users", handlerListUsers)
	commands.register("agg", handlerAgg)
	commands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commands.register("feeds", handlerFeeds)
	commands.register("follow", middlewareLoggedIn(handlerFollow))
	commands.register("following", middlewareLoggedIn(handlerFollowing))
	commands.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	commands.register("browse", middlewareLoggedIn(handlerBrowse))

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

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.config.CurrentUserName)
		if err != nil {
			return err
		}
		return handler(s, cmd, user)
	}
}
