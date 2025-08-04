package handlers

import (
	"context"
	"encoding/json"
	"government-scheme/ashishlakhimale23/database"
	"government-scheme/ashishlakhimale23/utils"
	"net/http"
)

func Signup(w http.ResponseWriter,r *http.Request){

	var user database.User 
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil{
		utils.SendError(w,http.StatusBadRequest,"Invalid type of data")
		return
	}

	ctx := context.Background()
	queries := database.New(utils.DB)

	_, err := queries.GetUser(ctx, user.Email)

	if err == nil{
		utils.SendError(w,http.StatusConflict,"User already exists")
		return 
	}

    hash ,err := utils.GenerateHash(user.Password)

	if err != nil{
        utils.SendError(w,http.StatusInternalServerError,"Internal server error")
		return 
	}

	userDetails,err := queries.InsertUser(ctx, database.InsertUserParams{
		Username: user.Username,
		Email:    user.Email,
		Password: hash,
	})

	if err != nil{
		utils.SendError(w,http.StatusInternalServerError,"Internal server error")
		return 
	}
    token,err := utils.GenerateJwtToken(userDetails.Email)

    if err != nil{
		utils.SendError(w,http.StatusInternalServerError,"Internal server error")
		return 
	}

	utils.SendSuccess(w,http.StatusCreated,token)
}

func Signin(w http.ResponseWriter,r *http.Request){
    var user database.User

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil{
		http.Error(w,"No correct body found",http.StatusBadRequest)
		return
	}

    ctx := context.Background()
	queries := database.New(utils.DB)

	_,err := queries.GetUser(ctx,user.Email)

	if err != nil{
		utils.SendError(w,http.StatusConflict,"User doesnt exists")
		return 
	}

    token,err := utils.GenerateJwtToken(user.Email)

    if err != nil{
		utils.SendError(w,http.StatusInternalServerError,"Internal server error")
		return 
	}

	utils.SendSuccess(w,http.StatusCreated,token)
}