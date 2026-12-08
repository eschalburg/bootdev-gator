package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	fmt.Println("Handling login command")

	if len(cmd.args) == 0 {
		fmt.Println("No arguments provided for login command")
		return errors.New("1")
	}
	
	// Make sure user exists
	user, err := s.db.GetUser(context.Background(), cmd.args[0])
	if errors.Is(err, sql.ErrNoRows) {
		fmt.Println("User does not exist:", cmd.args[0])
		return err
	} else if err != nil {
		fmt.Println("Error fetching user:", err)
		return err
	}

	err = s.cfg.SetUser(user.Name)
	if err != nil {
		fmt.Println("Error writing config:", err)
		return err
	}
	fmt.Println("Username set to:", s.cfg.CurrentUser)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		fmt.Println("No arguments provided for register command")
		return errors.New("1")
	}
	username := cmd.args[0]
	user, err := s.db.CreateUser(context.Background(), username)
	if err != nil {
		fmt.Println("Error creating user:", err)
		return err
	}
	s.cfg.SetUser(username)
	fmt.Println("User created:", user)
	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		fmt.Println("Error resetting users:", err)
		return err
	}
	fmt.Println("All users have been deleted")

	err = s.db.DeleteFeeds(context.Background())
	if err != nil {
		fmt.Println("Error deleting feeds:", err)
		return err
	}
	fmt.Println("All feeds have been deleted")
	
	return nil
}

func handlerList(s *state, cmd command) error {
	users, err := s.db.ListUsers(context.Background())
	if err != nil {
		fmt.Println("Error listing users:", err)
		return err
	}
	fmt.Println("Users:")
	for _, user := range users {
		if user.Name == s.cfg.CurrentUser {
			fmt.Println("-", user.Name, "(current)")
		} else {
			fmt.Println("-", user.Name)
		}
	}
	return nil
}