package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/gundamdouble00/blog-aggregator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("login command must have the \"name\" argument")
	}

	s.cfg.CurrentUsrName = cmd.args[0]
	_, err := s.db.GetUser(context.Background(), s.cfg.CurrentUsrName)
	if err != nil {
		return err
	}

	err = s.cfg.SetUser(s.cfg.CurrentUsrName)
	if err != nil {
		return fmt.Errorf("error when setting login user")
	}

	fmt.Printf("user %s has been set\n", s.cfg.CurrentUsrName)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	// Check the number of arguments
	if len(cmd.args) == 0 {
		return errors.New("register command must have the \"name\" argument")
	}
	usrName := cmd.args[0]

	// Check user existed or not
	_, err := s.db.GetUser(context.Background(), usrName)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("database error: %w", err)
	}
	if err == nil {
		return errors.New("user have already existed")
	}

	// Register user
	createParams := &database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      cmd.args[0],
	}
	_, err = s.db.CreateUser(context.Background(), *createParams)
	if err != nil {
		return errors.New("error when registering user")
	}

	s.cfg.CurrentUsrName = usrName
	err = s.cfg.SetUser(s.cfg.CurrentUsrName)
	if err != nil {
		return fmt.Errorf("error when setting login user")
	}

	fmt.Printf("User %s was created\n", usrName)
	return nil
}

func handlerReset(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return errors.New("reset command must not have arguments")
	}

	if err := s.db.DeleteAllUsers(context.Background()); err != nil {
		return fmt.Errorf("couldn't reset database: %w", err)
	}

	return nil
}

func handlerUsers(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return errors.New("reset command must not have arguments")
	}

	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't list users: %w", err)
	}

	for _, curUser := range users {
		usrInfo := "* " + curUser
		if curUser == s.cfg.CurrentUsrName {
			usrInfo += " (current)"
		}
		fmt.Printf("%s\n", usrInfo)
	}

	return nil
}

func (c *commands) run(s *state, cmd command) error {
	f, ok := c.cmds[cmd.name]
	if !ok {
		return fmt.Errorf("invalid command: %s", cmd.name)
	}
	err := f(s, cmd)
	return err
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.cmds[name] = f
}
