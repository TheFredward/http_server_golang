package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/TheFredward/http_server_golang/internal/auth"
	"github.com/TheFredward/http_server_golang/internal/database"
)

type usrParams struct {
	Email            string `json:"email"`
	Password         string `json:"password"`
	ExpiresInSeconds *int   `json:"expires_in_seconds"`
}
type LoginResponse struct {
	User
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

func decodeUsrBodyParams(r *http.Request) (usrParams, error) {
	decode := json.NewDecoder(r.Body)
	resUsrParams := usrParams{}
	err := decode.Decode(&resUsrParams)
	if err != nil {
		return usrParams{}, fmt.Errorf("unable to decode request: %w", err)
	}
	if len(resUsrParams.Email) == 0 {
		return usrParams{}, fmt.Errorf("email not found: %w", err)
	}
	if len(resUsrParams.Password) == 0 {
		return usrParams{}, fmt.Errorf("missing password: %w", err)
	}

	return resUsrParams, nil
}
func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	usrParms, err := decodeUsrBodyParams(r)
	if err != nil {
		respondWithErr(w, 400, err.Error())
	}
	hashedPass, err := auth.HashPassword(usrParms.Password)
	if err != nil {
		respondWithErr(w, 400, "Failed to hash password")
		return
	}
	createduser := database.CreateUserParams{
		Email:          usrParms.Email,
		HashedPassword: hashedPass,
	}
	dbUsr, err := cfg.db.CreateUser(r.Context(), createduser)
	if err != nil {
		log.Fatal("Unable to create user", err)
		return
	}
	createdUsr := User{
		ID:        dbUsr.ID,
		CreatedAt: dbUsr.CreatedAt,
		UpdatedAt: dbUsr.UpdatedAt,
		Email:     dbUsr.Email,
	}
	respondWithJson(w, 201, createdUsr)
}

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	decode := json.NewDecoder(r.Body)
	usrParms := usrParams{}
	err := decode.Decode(&usrParms)
	if err != nil {
		log.Fatal("Unable to decode req body from user: ", err)
		return
	}
	seconds := 3600
	if usrParms.ExpiresInSeconds != nil {
		seconds = *usrParms.ExpiresInSeconds
		if seconds > 3600 {
			seconds = 3600

		}
	}
	foundUser, err := cfg.db.GetUser(r.Context(), usrParms.Email)
	if err != nil {
		respondWithErr(w, 401, "incorrect email or password")
		return
	}
	validUsrFound, err := auth.CheckPasswordHahs(usrParms.Password, foundUser.HashedPassword)
	if !validUsrFound || err != nil {
		respondWithErr(w, 401, "incorrect email or password")
		return
	}
	userToken, err := auth.MakeJWT(foundUser.ID, cfg.secret, time.Duration(seconds)*time.Second)
	if err != nil {
		respondWithErr(w, 401, err.Error())
		return
	}
	expireInHours := 1440 * time.Hour
	refreshToken := auth.MakeRefreshToken()
	tokenData := database.SaveRefreshTokenParams{
		Token:     refreshToken,
		UserID:    foundUser.ID,
		ExpiresAt: time.Now().Add(expireInHours),
	}
	savedToken, err := cfg.db.SaveRefreshToken(r.Context(), tokenData)
	if err != nil {
		respondWithErr(w, 401, err.Error())
		return
	}
	localuser := User{
		ID:        foundUser.ID,
		CreatedAt: foundUser.CreatedAt,
		UpdatedAt: foundUser.UpdatedAt,
		Email:     foundUser.Email,
	}
	usrLoginResp := LoginResponse{
		User:         localuser,
		Token:        userToken,
		RefreshToken: savedToken.Token,
	}
	respondWithJson(w, 200, usrLoginResp)
}

func (cfg *apiConfig) handlerUpdateUser(w http.ResponseWriter, r *http.Request) {
	accessToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithErr(w, 401, err.Error())
		return
	}
	reqUsrBody, err := decodeUsrBodyParams(r)
	if err != nil {
		respondWithErr(w, 400, err.Error())
		return
	}
	hashedPassword, err := auth.HashPassword(reqUsrBody.Password)
	if err != nil {
		respondWithErr(w, 400, "Failed to hash updated password")
		return
	}
	userUuid, err := auth.ValidateJWT(accessToken, cfg.secret)
	if err != nil {
		respondWithErr(w, 401, "Unathorized")
		return
	}
	updatedUserParams := database.UpdateUserAccParams{
		Email:          reqUsrBody.Email,
		HashedPassword: hashedPassword,
		ID:             userUuid,
	}
	updatedUserData, err := cfg.db.UpdateUserAcc(r.Context(), updatedUserParams)
	if err != nil {
		respondWithErr(w, 401, err.Error())
		return
	}

	respondWithJson(w, 200, User{
		Email: updatedUserData.Email,
	})
}
