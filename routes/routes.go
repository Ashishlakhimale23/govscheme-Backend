package routes

import (
	"government-scheme/ashishlakhimale23/handlers"

	"github.com/gorilla/mux"
)

func Routes() *mux.Router{
	r := mux.NewRouter()

	r.HandleFunc("/signup",handlers.Signup).Methods("POST")
	r.HandleFunc("/signin",handlers.Signin).Methods("POST")
	r.HandleFunc("/createscheme",handlers.AddScheme).Methods("POST")
	r.HandleFunc("/getschemebyid",handlers.GetSchemeById).Methods("GET")
	r.HandleFunc("/getschemesbycategory",handlers.GetSchemeByCategory).Methods("GET")
	r.HandleFunc("/getallschemes",handlers.GetAllSchemes).Methods("GET")

	return r

}
