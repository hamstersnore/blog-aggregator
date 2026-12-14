package main

import (
	"errors"
)

type command struct {
	name      string
	arguments []string
}

type commands struct {
	content map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	currentCommand, ok := c.content[cmd.name]
	if !ok {
		return errors.New("Command not found")
	}
	return currentCommand(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.content[name] = f
}
