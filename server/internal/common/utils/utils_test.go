package utils

import (
	"fmt"
	"testing"
)

func TestPasswordHash(t *testing.T) {
	passwordHash, err := HashPassword("admin123")
	if err != nil {
		return
	}
	fmt.Println(passwordHash)
}
