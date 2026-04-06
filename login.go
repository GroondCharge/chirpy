package main

import (
	"chirpy/internal/auth"
	"chirpy/internal/database"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func userFromDb(usr database.User) User {
	return User{
		ID:        usr.ID,
		CreatedAt: usr.CreatedAt,
		UpdatedAt: usr.UpdatedAt,
		Email:     usr.Email,
	}
}
func (c *apiConfig) loginHandler(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		respondWithError(w, 503, "Internal server error")
		return
	}
	defer r.Body.Close()
	type authStruct struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	userCredentials := authStruct{}
	err = json.Unmarshal(data, &userCredentials)
	if err != nil {
		respondWithError(w, 503, "error while unmarshaling")
		return
	}
	usr, err := c.dbQueries.GetUserFromEmail(r.Context(), userCredentials.Email)
	fmt.Println(usr, err)
	fmt.Printf("-%v-\nI%vI\n-%v-\n", err, errors.New("sql: no rows in result set"), (err == errors.New("sql: no rows in result set")))
	if err != nil {
		if err == errors.New("sql: no rows in result set") {
			respondWithError(w, 404, "user not found")
			return
		} else {
			respondWithError(w, 503, "error while performing query")
		}
		return
	}
	fmt.Printf("HashedPass: %v\nusr.Hashedpassword: %v\n", userCredentials.Password, usr.HashedPassword)
	doesItMatch, err := auth.CheckPasswordHash(userCredentials.Password, usr.HashedPassword)
	if err != nil {
		respondWithError(w, 503, "unable to perform hash matching")
		return
	}
	if !doesItMatch {
		respondWithError(w, 401, "Unauthorized")
		return
	}
	respondWithJSON(w, 200, userFromDb(usr))
}
