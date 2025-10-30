package main

import (
	"context"
	"fmt"
)

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil{
		return fmt.Errorf("failed to delte users : %w", err)

	}
	fmt.Println("database reset")
	return nil
}