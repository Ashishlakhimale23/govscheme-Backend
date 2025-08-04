package routes

import (
	"government-scheme/ashishlakhimale23/handlers"

	"github.com/gorilla/mux"
)

func Routes() *mux.Router{
	r := mux.NewRouter()

	r.HandleFunc("/signup",handlers.Signup).Methods("POST")
	r.HandleFunc("/signin",handlers.Signin).Methods("POST")

	return r

}
