package main

import (
	"fmt"
	"os"

	"github.com/hamstersnore/blog-aggregator/internal/config"
)

func main() {
	c, err := config.Read()
	if err != nil {
		fmt.Println(err)
		os.Exit(100)
	}
	s := state{}
	s.config = &c

	commands := commands{}
	commands.content = make(map[string]func(*state, command) error)

	commands.register("login", handlerLogin)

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
}
