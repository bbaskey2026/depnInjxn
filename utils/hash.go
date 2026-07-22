package utils

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

const (
	// bcryptCost defines the hashing cost factor
	bcryptCost = 12
)

// HashPassword hashes a plain-text password using bcrypt
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("password cannot be empty")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}

	return string(hashed), nil
}

// CheckPassword compares a plain-text password with a hashed password
func CheckPassword(plainPassword, hashedPassword string) bool {
	err := bcrypt.CompareHashAndPassword(
		[]byte(hashedPassword),
		[]byte(plainPassword),
	)
	return err == nil
}
