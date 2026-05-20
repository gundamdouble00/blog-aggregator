package main

import (
	"context"
	"fmt"

	"github.com/gundamdouble00/blog-aggregator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, c command) error {
		ctx := context.Background()
		currentUser, err := s.db.GetUser(ctx, s.cfg.CurrentUsrName)
		if err != nil {
			return fmt.Errorf("couldn't get user: %w", err)
		}
		return handler(s, c, currentUser)
	}
}
