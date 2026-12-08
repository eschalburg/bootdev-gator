package main

import (
	"context"
	"fmt"

	"github.com/eschalburg/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(s *state, cmd command) error {
	return func(s *state, cmd command) error {
		fmt.Println("Current user:", s.cfg.CurrentUser)
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUser)
		if err != nil {
			return fmt.Errorf("Error getting user: %v", err)
		}
		s.cfg.CurrentUser = user.Name
		fmt.Println("Logged in as user:", s.cfg.CurrentUser)
		return handler(s, cmd, user)
	}
}