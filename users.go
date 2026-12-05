package main

import (
	"encoding/json"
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
	Token string `json:"token"`
}

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	decode := json.NewDecoder(r.Body)
	usrParms := usrParams{}
	err := decode.Decode(&usrParms)
	if err != nil {
		log.Fatal("Unable to decode req body from user: ", err)
		return
	}
	if len(usrParms.Email) == 0 {
		respondWithErr(w, 400, "Email required!")
		return
	}
	if len(usrParms.Password) == 0 {
		respondWithErr(w, 400, "Password is required!")
		return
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
	localuser := User{
		ID:        foundUser.ID,
		CreatedAt: foundUser.CreatedAt,
		UpdatedAt: foundUser.UpdatedAt,
		Email:     foundUser.Email,
	}
	usrLoginResp := LoginResponse{
		User:  localuser,
		Token: userToken,
	}
	respondWithJson(w, 200, usrLoginResp)
}
