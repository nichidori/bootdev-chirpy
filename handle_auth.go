package main

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/nichidori/chirpy/internal/auth"
	"github.com/nichidori/chirpy/internal/database"
)

func (cfg *apiConfig) handleCreateUser(w http.ResponseWriter, req *http.Request) {
	defer req.Body.Close()

	dat, err := io.ReadAll(req.Body)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request")
		return
	}

	type request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var reqData request
	if err := json.Unmarshal(dat, &reqData); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request")
		return
	}

	hashed_password, err := auth.HashPassword(reqData.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	user, err := cfg.dbQueries.CreateUser(req.Context(), database.CreateUserParams{
		Email:          reqData.Email,
		HashedPassword: hashed_password,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respData := User{
		ID:          user.ID.String(),
		CreatedAt:   user.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   user.UpdatedAt.UTC().Format(time.RFC3339),
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	}
	respondWithJSON(w, http.StatusCreated, respData)
}

func (cfg *apiConfig) handleUpdateUser(w http.ResponseWriter, req *http.Request) {
	jwt, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	userId, err := auth.ValidateJWT(jwt, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	defer req.Body.Close()

	dat, err := io.ReadAll(req.Body)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request")
		return
	}

	type request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var reqData request
	if err := json.Unmarshal(dat, &reqData); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request")
		return
	}

	hashed_password, err := auth.HashPassword(reqData.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	user, err := cfg.dbQueries.UpdateUser(req.Context(), database.UpdateUserParams{
		ID:             userId,
		Email:          reqData.Email,
		HashedPassword: hashed_password,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respData := User{
		ID:          user.ID.String(),
		CreatedAt:   user.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   user.UpdatedAt.UTC().Format(time.RFC3339),
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	}
	respondWithJSON(w, http.StatusOK, respData)
}

func (cfg *apiConfig) handleLogin(w http.ResponseWriter, req *http.Request) {
	defer req.Body.Close()

	dat, err := io.ReadAll(req.Body)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request")
		return
	}

	type request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var reqData request
	if err := json.Unmarshal(dat, &reqData); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request")
		return
	}

	user, err := cfg.dbQueries.GetUserByEmail(req.Context(), reqData.Email)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	valid, err := auth.CheckPasswordHash(reqData.Password, user.HashedPassword)
	if err != nil || !valid {
		respondWithError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	jwt, err := auth.MakeJWT(user.ID, cfg.jwtSecret, cfg.jwtExpiresIn)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	refreshToken := auth.MakeRefreshToken()
	refreshTokenExpiresAt := time.Now().Add(time.Hour * 24 * 60)

	if _, err := cfg.dbQueries.CreateRefreshToken(req.Context(), database.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    user.ID,
		ExpiresAt: refreshTokenExpiresAt,
		RevokedAt: sql.NullTime{},
	}); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	type response struct {
		User
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
	}

	respData := response{
		User: User{
			ID:          user.ID.String(),
			CreatedAt:   user.CreatedAt.UTC().Format(time.RFC3339),
			UpdatedAt:   user.UpdatedAt.UTC().Format(time.RFC3339),
			Email:       user.Email,
			IsChirpyRed: user.IsChirpyRed,
		},
		Token:        jwt,
		RefreshToken: refreshToken,
	}
	respondWithJSON(w, http.StatusOK, respData)
}

func (cfg *apiConfig) handleRefresh(w http.ResponseWriter, req *http.Request) {
	token, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	refreshToken, err := cfg.dbQueries.GetRefreshToken(req.Context(), token)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}

	if time.Now().After(refreshToken.ExpiresAt) {
		respondWithError(w, http.StatusUnauthorized, "refresh token has expired")
		return
	}

	if refreshToken.RevokedAt.Valid {
		respondWithError(w, http.StatusUnauthorized, "refresh token has been revoked")
		return
	}

	user, err := cfg.dbQueries.GetUserFromRefreshToken(req.Context(), refreshToken.Token)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	jwtExpiresIn := time.Hour
	jwt, err := auth.MakeJWT(user.ID, cfg.jwtSecret, jwtExpiresIn)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	type response struct {
		Token string `json:"token"`
	}

	respData := response{
		Token: jwt,
	}
	respondWithJSON(w, http.StatusOK, respData)
}

func (cfg *apiConfig) handleRevoke(w http.ResponseWriter, req *http.Request) {
	token, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	if err := cfg.dbQueries.RevokeToken(req.Context(), token); err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}
