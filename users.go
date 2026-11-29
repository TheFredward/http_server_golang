package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/TheFredward/http_server_golang/internal/auth"
	"github.com/TheFredward/http_server_golang/internal/database"
)

type usrParams struct {
	Email    string `json:"email"`
	Password string `json:"password"`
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
	localuser := User{
		ID:        foundUser.ID,
		CreatedAt: foundUser.CreatedAt,
		UpdatedAt: foundUser.UpdatedAt,
		Email:     foundUser.Email,
	}
	respondWithJson(w, 200, localuser)
}
