package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func respondWithJson(w http.ResponseWriter,code int,payload  interface{}){
	data,err:=json.Marshal(payload)
	if err !=nil{
		log.Println("failed to Marshal json response %v",payload)
			w.WriteHeader(500)
			return
	}
	w.Header().Add("Content-Type","application/json")
	w.WriteHeader(code)
	w.Write(data)

}
func respondWithError(w http.ResponseWriter,code int,msg string){
		if code>499{
			log.Println("Responsing with 5XX error")
			w.WriteHeader(500)

		}
		type errResponse struct{
				Msg string `json:"error"`
		}
		respondWithJson(w,code,errResponse{
			Msg:msg,
		})
}