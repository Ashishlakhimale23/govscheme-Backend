package main

import (
	"fmt"
	"government-scheme/ashishlakhimale23/routes"
	"government-scheme/ashishlakhimale23/utils"
	"net/http"
)

func main(){

	r := routes.Routes()
	utils.Connect()


	fmt.Println("Miragtions finished")

	http.ListenAndServe(":8080",r)

}