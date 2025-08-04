package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"government-scheme/ashishlakhimale23/database"
	"government-scheme/ashishlakhimale23/utils"
	"net/http"
)

type Scheme struct {
	database.Scheme
	Faqs []map[string]string `json:"faqs"`
}

func AddScheme(w http.ResponseWriter, r *http.Request) {
	var userScheme Scheme

	if err := json.NewDecoder(r.Body).Decode(&userScheme); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid data")
		return
	}

	fmt.Printf("%v",userScheme.Faqs)

	ctx := context.Background()
	queries := database.New(utils.DB)

	schemeData, err := queries.InsertScheme(ctx, database.InsertSchemeParams{

		Title:              userScheme.Title,
		Category:           userScheme.Category,
		Shortdescription:   userScheme.Shortdescription,
		Deadline:           userScheme.Department,
		Documents:          userScheme.Documents,
		Eligibility:        userScheme.Eligibility,
		Applicationprocess: userScheme.Applicationprocess,
		Website:            userScheme.Website,
		Benefit:            userScheme.Benefit,
		Department:         userScheme.Department,
		Contact:            userScheme.Contact,
		Color:              userScheme.Color,
	})

	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Error while inserting")
		return
	}

	for _, value := range userScheme.Faqs {

		for k, v := range value {
		    data , err := queries.InsertFaqs(ctx, database.InsertFaqsParams{
				Question: k,
				Answer:   v,
				SchemeID: sql.NullInt32{Int32: schemeData.ID, Valid: true},
			})

			fmt.Println(data)
			if err != nil {
				utils.SendError(w,http.StatusInternalServerError,"Error while uploading")
				return
			}
		}
	}

	utils.SendSuccess(w,http.StatusCreated,schemeData.ID)
}

func GetSchemeById(w http.ResponseWriter,r *http.Request){
	var scheme Scheme
	var faqs []map[string]string

	ctx := context.Background()
	queries := database.New(utils.DB)

	schemeData,err := queries.GetSchemeById(ctx,6)

	if err != nil{
		utils.SendError(w,http.StatusInternalServerError,"Internal server error")
		return 
	}

	faqsData,err := queries.GetFaqById(ctx,sql.NullInt32{Int32: 6, Valid: true})

	if err != nil{
		utils.SendError(w,http.StatusInternalServerError,"Internal server error")
		return 
	}

	for i:=0;i<len(faqsData) -1 ;i++{
		faqs = append(faqs, map[string]string{"question":faqsData[i].Answer,"answer":faqsData[i+1].Answer})
	}

	scheme = Scheme{
		Scheme: schemeData,
		Faqs:   faqs,
	}

	w.Header().Set("Content-Type", "application/json")
	utils.SendSuccess(w,http.StatusOK,scheme)
}


func GetSchemeByCategory(w http.ResponseWriter,r *http.Request){
    
	ctx := context.Background()
	queries := database.New(utils.DB)

	schemeData,err := queries.GetByCategory(ctx,"Housing")

	if err != nil{
		utils.SendError(w,http.StatusInternalServerError,"Internal server error")
		return 
	}

	w.Header().Set("Content-Type", "application/json")
	utils.SendSuccess(w,http.StatusOK,schemeData)
}

func GetAllSchemes(w http.ResponseWriter,r *http.Request){
	
	ctx := context.Background()
	queries := database.New(utils.DB)

	schemeData,err := queries.GetAllScheme(ctx)

	if err != nil{
		utils.SendError(w,http.StatusInternalServerError,"Internal server error")
		return 
	}

	w.Header().Set("Content-Type", "application/json")
	utils.SendSuccess(w,http.StatusOK,schemeData)

}