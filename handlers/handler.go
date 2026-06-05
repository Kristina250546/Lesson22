package handlers

import (
	"blogAPI/database"
	"blogAPI/middeware"
	"blogAPI/models"
	"blogAPI/utils"
	"encoding/json"
	"fmt"
	"go/token"
	"net/http"
	"strconv"
)

func RegisterUser(w http.ResponseWriter, r *http.Request){

//collect registration details

var request models.User
err :=json.NewDecoder(r.Body).Decode(&request)
if err != nil {
	http.Error(w, err.Error(), http.StatusBadRequest)
	return
}

// check if the user already exist 

var user models.User
err = database.Db.Where("email = ?", request.Email).First(&user).Error

// if error is zero, it means we found someone

if err == nil {
	http.Error(w, "user already exists", http.StatusBadRequest)
	return
}

// if len(request.Password) < 8 {

//}

// hash password

hashPassword, err := utils.HashPassword(request.Password)
if err != nil {
	http.Error(w, "unable to hash password", http.StatusBadRequest)
	return
}

request.Password = hashPassword

// add the user into the db

err = database.Db.Create(&request).Error
if err != nil {
	http.Error(w, "unable to create user ", http.StatusInternalServerError)
	return
}

// send response back to client

w.WriteHeader(http.StatusOK)
fmt.Fprintln(w, "user created successfully")

}

func Login(w http.ResponseWriter, r *http.Request){
	// ready to receive and decode login details(requst body)

	var loginRequest models.LoginRequest
	err := json.NewDecoder(r.Body).Decode(&loginRequest)
	if err != nil {
		http.Error(w, err.Error(),http.StatusBadRequest)
		return

	}

	//check if user exist

	var user models.User
	err = database.Db.Where("email = ?", loginRequest.Email).First(&user).Error
      if err != nil {
		http.Error(w,"this user does not exist", http.StatusBadRequest)
		return
	  }

	//check if the user password matches what we have in our db

         err = utils.ComparePasswords(loginRequest.Password, user.Password)
		 if err != nil {
		http.Error(w,"invalid password", http.StatusBadRequest)
		return

}


// convert from unit -> int -> string
   idStr := strconv.Itoa(int(user.ID))

 // generate a token

 token, err := middeware.GenerateJWT(idStr)
 if err != nil {
	http.Error(w, "unable to generate token", http.StatusInternalServerError)
	return
 }
 //send a respose
 w.WriteHeader(http.StatusOK)
 json.NewEncoder(w).Encode(token)


}

func CreatePost(w http.ResponseWriter, r *http.Request){
	var post models.Post
	err := json.NewDecoder(r.Body).Decode(&post)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	
}
		 