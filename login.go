package main

import (
	"chirpy/internal/auth"
	"chirpy/internal/database"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type noMailUser struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
}

func noPassUserFromDb(usr database.User, token string, rToken string) noMailUser {
	return noMailUser{
		ID:           usr.ID,
		CreatedAt:    usr.CreatedAt,
		UpdatedAt:    usr.UpdatedAt,
		Email:        usr.Email,
		IsChirpyRed:  usr.IsChirpyRed,
		Token:        token,
		RefreshToken: rToken,
	}
}

type barebonesUser struct {
	ID          uuid.UUID `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Email       string    `json:"email"`
	IsChirpyRed bool      `json:"is_chirpy_red"`
}

func noPassUsr(usr database.User) barebonesUser {
	return barebonesUser{
		ID:          usr.ID,
		CreatedAt:   usr.CreatedAt,
		UpdatedAt:   usr.UpdatedAt,
		Email:       usr.Email,
		IsChirpyRed: usr.IsChirpyRed,
	}
}
func (c *apiConfig) loginHandler(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		respondWithError(w, 503, "Internal server error")
		return
	}
	myExpiration := time.Duration(time.Second * 3600)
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
	token, err := auth.MakeJWT(usr.ID, c.jwtSecret, myExpiration)

	doesItMatch, err := auth.CheckPasswordHash(userCredentials.Password, usr.HashedPassword)
	if err != nil {
		respondWithError(w, 503, "unable to perform hash matching")
		return
	}
	if !doesItMatch {
		respondWithError(w, 401, "Incorrect email or password")
		return
	}
	//tokenatorrrrrrrr
	rToken := auth.MakeRefreshToken()

	c.dbQueries.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     rToken,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		ExpiresAt: time.Now().Add(time.Hour * 24 * 60),
		UserID:    usr.ID,
	})

	respondWithJSON(w, 200, noPassUserFromDb(usr, token, rToken))
}

func (c *apiConfig) updateUser(w http.ResponseWriter, r *http.Request) {
	bearer, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 403, "Unauthorized")
		return
	}
	usr, err := auth.ValidateJWT(bearer, c.jwtSecret)
	if err != nil {
		respondWithError(w, 403, "Unauthorized")
		return
	}
	type EmailAndPw struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	data, err := io.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		respondWithError(w, 503, "could not read body")
		return
	}
	crd := EmailAndPw{}
	err = json.Unmarshal(data, &crd)
	if err != nil {
		respondWithError(w, 503, "couldnt work with credentials")
		return
	}

	if crd.Email != uuid.Nil.String() {
		c.dbQueries.UpdateUsersEmail(r.Context(), database.UpdateUsersEmailParams{
			ID:    usr,
			Email: crd.Email,
		})
	}
	if crd.Password != "" {
		hashPass, err := auth.HashPassword(crd.Password)
		if err != nil {
			respondWithError(w, 503, "couldnt work with password")
			return
		}
		c.dbQueries.UpdateUserPwd(r.Context(), database.UpdateUserPwdParams{
			ID:             usr,
			HashedPassword: hashPass,
		})
	}
	updatedUser, err := c.dbQueries.GetUserFromID(r.Context(), usr)
	if err != nil {
		respondWithError(w, 503, "error whilst getting user")
		return
	}
	publicUser := noPassUsr(updatedUser)
	respondWithJSON(w, 200, publicUser)
}

func (c *apiConfig) refreshHandler(w http.ResponseWriter, r *http.Request) {
	bearer, err := auth.GetBearerToken(r.Header)

	if err != nil {
		respondWithError(w, 503, "could not get bearer")
	}
	usr, err := c.dbQueries.GetUserFromRefreshToken(r.Context(), bearer)
	fmt.Printf("USER or result of query %v\n", usr)
	if err != nil {
		respondWithError(w, 401, "could not get user based on this bearer")
		return
	}
	if usr.RevokedAt.Valid == true {
		respondWithError(w, 401, "token expired")
		return
	}
	fmt.Printf("EpiresAt: %v\nTime now: %v\n checker %v", usr.ExpiresAt, time.Now(), time.Now().After(usr.ExpiresAt))
	if time.Now().After(usr.ExpiresAt) {
		//update user and revoke
		c.dbQueries.RevokeRefreshToken(r.Context(), bearer)
		respondWithError(w, 401, "token expired")
		return
	}
	type tokenOnly struct {
		Token string `json:"token"`
	}
	// result, err := c.dbQueries.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
	// 	Token:     rToken,
	// 	CreatedAt: time.Now(),
	// 	UpdatedAt: time.Now(),
	// 	ExpiresAt: time.Now().Add(time.Hour * 24 * 60),
	// 	UserID:    usr.ID,
	// })
	myExpiration := time.Duration(time.Second * 3600)
	accessToken, err := auth.MakeJWT(usr.ID, c.jwtSecret, myExpiration)
	if err != nil {
		respondWithError(w, 503, "error creating accesstoken")
		return
	}
	respondWith := tokenOnly{
		Token: accessToken,
	}
	respondWithJSON(w, 200, respondWith)
}
func (c *apiConfig) revokeHandler(w http.ResponseWriter, r *http.Request) {
	bearer, err := auth.GetBearerToken(r.Header)

	if err != nil {
		respondWithError(w, 503, "could not get bearer")
	}
	c.dbQueries.RevokeRefreshToken(r.Context(), bearer)
	respondWithError(w, 204, "")
}

func (c *apiConfig) deleteChirp(w http.ResponseWriter, r *http.Request) {
	//checking authentication first
	bearer, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "unathorized")
		return
	}
	usrID, err := auth.ValidateJWT(bearer, c.jwtSecret)
	if err != nil {
		respondWithError(w, 403, "Unauthorized")
		return
	}
	//user got, time to get the chirp

	// R O F L M A O
	path := r.PathValue("chirpID")
	if path == "" {
		respondWithError(w, 404, "not found")
	}
	chosenChirp, err := uuid.Parse(path)
	if err != nil {
		respondWithError(w, 503, "could not parse uuid")
		return
	}
	singleChirp, err := c.dbQueries.GetChirp(r.Context(), chosenChirp)
	if err != nil {
		respondWithError(w, 404, "Not found")
		return
	}
	if singleChirp.UserID != usrID {
		respondWithError(w, 403, "Unauthorized")
		return
	}
	c.dbQueries.DeleteChirp(r.Context(), chosenChirp)
	respondWithJSON(w, 204, "")
}
