package main

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/google/uuid"
)

func (cfg *apiConfig) handlePolkaWebhook(w http.ResponseWriter, req *http.Request) {
	defer req.Body.Close()

	dat, err := io.ReadAll(req.Body)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request")
		return
	}

	type request struct {
		Event string `json:"event"`
		Data  struct {
			UserID string `json:"user_id"`
		} `json:"data"`
	}

	var reqData request
	if err := json.Unmarshal(dat, &reqData); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request")
		return
	}

	if reqData.Event != "user.upgraded" {
		respondWithJSON(w, http.StatusNoContent, nil)
		return
	}

	userId, err := uuid.Parse(reqData.Data.UserID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request")
		return
	}

	if _, err := cfg.dbQueries.UpgradeUserToChirpyRedByID(req.Context(), userId); err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}
