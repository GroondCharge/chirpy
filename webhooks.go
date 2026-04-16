package main

import (
	"chirpy/internal/auth"
	"encoding/json"
	"io"
	"net/http"

	"github.com/google/uuid"
)

func (c *apiConfig) webhookHandler(w http.ResponseWriter, r *http.Request) {
	type polka struct {
		Event string `json:"event"`
		Data  struct {
			UserID string `json:"user_id"`
		} `json:"data"`
	}
	submittedPolkaKey, err := auth.GetAPIKey(r.Header)
	if err != nil || submittedPolkaKey != c.polkaKey {
		respondWithError(w, 401, "unauthorized")
	}
	data, err := io.ReadAll(r.Body)
	if err != nil {
		respondWithError(w, 503, "invalid")
		return
	}
	defer r.Body.Close()
	polkaReq := polka{}
	err = json.Unmarshal(data, &polkaReq)
	if err != nil {
		respondWithError(w, 503, "could not decode")
		return
	}
	if polkaReq.Event != "user.upgraded" {
		respondWithJSON(w, 204, "")
		return
	}
	userID, err := uuid.Parse(polkaReq.Data.UserID)
	if err != nil {
		respondWithError(w, 503, "couldnt parse userid")
		return
	}
	usr, err := c.dbQueries.UpgradeUserRed(r.Context(), userID)
	if uuid.Nil == usr.ID {
		respondWithError(w, 404, "not found")
		return
	}
	if err != nil {
		respondWithError(w, 503, "error")
		return
	}
	respondWithJSON(w, 204, "")

}
