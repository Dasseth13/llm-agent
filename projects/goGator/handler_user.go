package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/Dasseth13/goGator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("username is required\n")
	}

	username := cmd.args[0]

	user, err := s.db.GetUser(context.Background(), username)
	if err != nil {
		return fmt.Errorf("User not found: %v\n", err)
	}

	s.cfg.SetUser(user.Name)
	fmt.Println("user has been set")
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("not enough arguments: user is required\n")
	}

	name := cmd.args[0]

	db := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
	}

	user, err := s.db.CreateUser(context.Background(), db)
	if err != nil {
		return fmt.Errorf("user creation failed: %v", err)
	}

	s.cfg.SetUser(user.Name)
	fmt.Printf("User's id is: %v\n", user.ID)
	fmt.Printf("User was created at: %v\n", user.CreatedAt)
	fmt.Printf("User's name is: %v\n", name)

	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return fmt.Errorf("table was not able to be reset: %v", err)
	}

	fmt.Println("Table was reset!")

	return nil
}

func handlerGetUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Could not retrieve users: %v", err)
	}

	for _, user := range users {
		username := user.Name
		isCurrent := (username == s.cfg.CurrentUserName)

		if isCurrent {
			fmt.Printf("* %s (current)\n", username)
		} else {
			fmt.Printf("* %s\n", username)
		}
	}

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.Name)
	if err != nil {
		return fmt.Errorf("Error retreiving feeds: %v", err)
	}

	if len(feeds) == 0 {
		return nil
	}

	fmt.Printf("User %s is following the below feeds:\n", user.Name)
	for _, feed := range feeds {
		fmt.Printf("\t * %s\n", feed.FeedName)
	}

	return nil
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		ctx := context.Background()
		username := s.cfg.CurrentUserName
		user, err := s.db.GetUser(ctx, username)
		if err != nil {
			return err
		}

		err = handler(s, cmd, user)
		if err != nil {
			return err
		}

		return nil
	}
}
