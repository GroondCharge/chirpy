package auth

import (
	"fmt"
	"runtime"

	"github.com/alexedwards/argon2id"
)

func HashPassword(password string) (string, error) {
	var defaultParams = &argon2id.Params{
		Memory:      64 * 1024,
		Iterations:  1,
		Parallelism: uint8(runtime.NumCPU()),
		SaltLength:  16,
		KeyLength:   32,
	}
	hash, err := argon2id.CreateHash(password, defaultParams)
	if err != nil {
		return "", err
	}
	return hash, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	fmt.Printf("password: %v\nhash: %v\n", password, hash)
	return argon2id.ComparePasswordAndHash(password, hash)
}
