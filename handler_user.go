package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hamstersnore/blog-aggregator/internal/database"
)

func handlerLogin(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) == 0 {
		return errors.New("No argument provided")
	}
	_, err := s.db.GetUser(context.Background(), cmd.arguments[0])
	if err != nil {
		return errors.New("User not found")
	}

	err = s.config.SetUser(cmd.arguments[0])
	if err != nil {
		return err
	}
	fmt.Printf("User %s has been set", cmd.arguments[0])
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return errors.New("No argument provided")
	}
	now := time.Now()
	params := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		Name:      cmd.arguments[0],
	}
	user, err := s.db.CreateUser(context.Background(), params)
	if err != nil {
		return err
	}
	s.config.SetUser(user.Name)
	fmt.Printf("User registered: %+v", user)
	return nil
}

func handlerReset(s *state, cmd command) error {
	return s.db.DeleteAllUsers(context.Background())
}

func handlerListUsers(s *state, cmd command) error {
	users, err := s.db.ListAllUsers(context.Background())
	if err != nil {
		return err
	}

	for i := range users {
		u := users[i]
		name := u.Name
		if s.config.CurrentUserName == name {
			name += " (current)"
		}
		fmt.Printf("* %s\n", name)
	}
	return nil
}
