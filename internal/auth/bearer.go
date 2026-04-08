package auth

import (
	"fmt"
	"net/http"
	"strings"
)

func GetBearerToken(headers http.Header) (string, error) {
	//fmt.Printf("all fricking headers: %v\n", headers)
	autHeaders := headers["Authorization"]
	//fmt.Printf("authHeaders: %v\n", autHeaders)
	token := ""
	found := false
	for _, eachHeader := range autHeaders {
		//fmt.Printf("\nEache goddamn header: %v\n", eachHeader)
		if strings.Split(eachHeader, " ")[0] == "Bearer" {
			found = true
			dirtyToken := strings.Split(eachHeader, " ")[1]
			token = strings.TrimSpace(string(dirtyToken))
			//fmt.Printf("Toooken: %v\n", token)
		}
	}
	if found == false {
		return "", fmt.Errorf("no bearer in authorization. Headers: %v\n", headers)
	}
	return token, nil
}
