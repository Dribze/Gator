package main

import (
	"fmt"
	"context"
	"time"
	"github.com/dribze/gator/internal/database"
	"github.com/google/uuid"
	
)

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("expects a arguement, recieved %d", (len(cmd.Args)))
	}
	ctx := context.Background()
	p := database.CreateUserParams{
		ID:			uuid.New(),
		CreatedAt:	time.Now(),
		UpdatedAt:	time.Now(),
		Name:		cmd.Args[0],
	}
	u, err := s.db.CreateUser(ctx, p)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	err = s.cfg.SetUser(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("failed to set username: %w" , err)
	}
	fmt.Println("user created:", u.Name)

	return nil

}


func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("expects a single arguement, recieved %d", (len(cmd.Args)))
	}
	_, err := s.db.GetUser(context.Background(), cmd.Args[0])
	if err != nil{
		return fmt.Errorf("couldn't find user: %w", err)
	}
	err = s.cfg.SetUser(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("failed to set username %w", err)
	}

	fmt.Println("user switched")
	return nil
}

func handlerListUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("failed to list users: %w", err)

	}
	for _, user := range users{
		if user.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %v (current)\n", user.Name)
			continue
		}
		fmt.Printf("* %v\n", user.Name)
	}
	return nil
}