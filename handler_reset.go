package main

import (
	"context"
	"fmt"
)

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteAllUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Failed to delete users: %v", err)
	}

	fmt.Println("All users have been deleted.")
	return nil
}
