package auth

import (
	"fmt"
	"net/http"
	"runtime"
	"strings"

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
	return argon2id.ComparePasswordAndHash(password, hash)
}

func GetAPIKey(headers http.Header) (string, error) {
	autHeaders := headers["Authorization"]
	//fmt.Printf("authHeaders: %v\n", autHeaders)
	token := ""
	found := false
	for _, eachHeader := range autHeaders {
		//fmt.Printf("\nEache goddamn header: %v\n", eachHeader)
		if strings.Split(eachHeader, " ")[0] == "ApiKey" {
			found = true
			dirtyToken := strings.Split(eachHeader, " ")[1]
			token = strings.TrimSpace(string(dirtyToken))
			//fmt.Printf("Toooken: %v\n", token)
		}
	}
	if found == false {
		return "", fmt.Errorf("no polka Key in authorization. Headers: %v\n", headers)
	}
	return token, nil
}
