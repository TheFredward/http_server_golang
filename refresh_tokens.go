package main

import (
	"net/http"
	"time"

	"github.com/TheFredward/http_server_golang/internal/auth"
)

type RefreshTokenResponse struct {
	Token string `json:"token"`
}

func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	foundHeader, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithErr(w, 403, err.Error())
	}
	user, err := cfg.db.GetUserFromRefreshToken(r.Context(), foundHeader)
	if err != nil {
		respondWithErr(w, 401, err.Error())
		return
	}
	if user.ExpiresAt.Before(time.Now()) {
		respondWithErr(w, 401, "Token is expired")
		return
	}
	if user.RevokedAt.Valid {
		respondWithErr(w, 401, "Token is expired")
		return
	}
	newToken, err := auth.MakeJWT(user.UserID, cfg.secret, time.Hour)
	if err != nil {
		respondWithErr(w, 401, err.Error())
		return
	}
	tokenResponse := RefreshTokenResponse{
		newToken,
	}
	respondWithJson(w, 200, tokenResponse)
}

func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {
	foundHeader, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithErr(w, 403, err.Error())
	}
	user, err := cfg.db.GetUserFromRefreshToken(r.Context(), foundHeader)
	if err != nil {
		respondWithErr(w, 401, err.Error())
		return
	}
	err = cfg.db.UpdateRefreshToken(r.Context(), user.Token)
	if err != nil {
		respondWithErr(w, 401, "Failed to update time on token")
		return
	}
	respondWithJson(w, 204, "")
}
