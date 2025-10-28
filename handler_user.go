package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Uday8897/RSSaggregator/internal/auth"
	"github.com/Uday8897/RSSaggregator/internal/database"
	"github.com/google/uuid"
)

	func (apiconfig * apiConfig )handlerCreateUser(w http.ResponseWriter,r * http.Request){
	type parameters struct{
		Name string `json:"name"`
	}
	decoder:=json.NewDecoder(r.Body)
	params:=parameters{}
	err:=decoder.Decode(&params)
	if err!=nil{
		respondWithError(w,400,fmt.Sprintf("Errror parsing json: %s",err))
		return 
	}
	user,err:=apiconfig.DB. CreateUser(r.Context(),database.CreateUserParams{
		ID:uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name: params.Name,


	})
	if err!=nil{
		respondWithError(w,400,fmt.Sprintf("Couldn't create User %s",err))
		return 
	}

	respondWithJson(w,200,convertUserDatabaseToUser(user))

	}

func (apiconfig *apiConfig ) hanlderGetUser(w http.ResponseWriter,r *http.Request){
	
	apiKey,err:=auth.GetApiKey( r.Header)
	if err!=nil{
		respondWithError(w,400,fmt.Sprintf("Auth error: %v",err))
		return 
	}
	user,err:=apiconfig.DB.GetUserByAPIKey(r.Context(),apiKey)
    if err!=nil{
		respondWithError(w,400,fmt.Sprintf("Couldn't find User:%v",err))
		return 
	}
	respondWithJson(w,200,convertUserDatabaseToUser(user))
} 	