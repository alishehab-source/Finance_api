package utils

import "golang.org/x/crypto/bcrypt"

func HashPassword(Password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(Password), bcrypt.DefaultCost)
	return string(bytes),err
}

func CheckPassword(hashedPassword, Password string) error{
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(Password))
}