package main

import (
	"chirpy/internal/auth"
	"chirpy/internal/database"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type noMailUser struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

func noPassUserFromDb(usr database.User) noMailUser {
	return noMailUser{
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
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			respondWithError(w, 401, "Incorrect email or password")
			return
		} else {
			respondWithError(w, 503, "error while performing query")
		}
		return
	}

	doesItMatch, err := auth.CheckPasswordHash(userCredentials.Password, usr.HashedPassword)
	if err != nil {
		respondWithError(w, 503, "unable to perform hash matching")
		return
	}
	if !doesItMatch {
		respondWithError(w, 401, "Incorrect email or password")
		return
	}
	respondWithJSON(w, 200, noPassUserFromDb(usr))
}
