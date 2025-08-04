package utils

import (
	"encoding/json"
	"log"
	"net/http"
)

func SendError(w http.ResponseWriter,statusCode int,message string){
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(map[string]string{"message":message});err != nil{
		log.Printf("Failded to send the error response :%v",err)
	}
}

func SendSuccess(w http.ResponseWriter,statusCode int,data interface{}){
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(map[string]interface{}{"data":data});err != nil{
		log.Printf("Failded to send the success response :%v",err)
	}
}

