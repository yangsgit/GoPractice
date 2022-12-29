package controllers

import (
	"encoding/json"
	"errors"
	"mybook/models"
	"net/http"

	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
)

var (
	secretKey string = "secretJwtKey"
)

var (
	ErrNotAuthenticated     = errors.New("controllers: not authenticated")
	ErrMsgNotAuthenticated  = "Not authenticated"
	ErrNotAuthorized        = errors.New("controllers: not authorized")
	ErrMsgNoAuthorized      = "Not authorized"
	ErrSignUpExistedUser    = errors.New("controller: user is already existed ")
	ErrMsgSignUpExistedUser = "User is already existed"
)

func SignUp(w http.ResponseWriter, r *http.Request) {
	us, err := models.MainUserService()
	if err != nil {
		panic(err)
	}
	defer us.Close()

	var user models.User

	err = json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	//TODO: need to check the error
	existedUser, _ := us.ByEmail(user.Email)

	if existedUser != nil {
		http.Error(w, ErrMsgSignUpExistedUser, http.StatusBadRequest)
		return
	}

	user.PasswordHash, err = HashPassword(user.PasswordHash)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	us.Create(&user)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func SignIn(w http.ResponseWriter, r *http.Request) {

	var authdetails models.Authentication
	err := json.NewDecoder(r.Body).Decode(&authdetails)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	us, err := models.MainUserService()

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	defer us.Close()

	authUser, notFondErr := us.ByEmail(authdetails.Email)

	check := CheckPasswordHash(authdetails.Password, authUser.PasswordHash)

	if !check {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if notFondErr != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	validToken, err := GenerateJWT(authUser.Email, authUser.Name)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var token models.Token
	token.Email = authUser.Email
	token.TokenString = validToken
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(token)
}

func IsAuthorized(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header["Token"] == nil {
			return
		}
		var mySigningKey = []byte(secretKey)
		token, err := jwt.Parse(r.Header["Token"][0], func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, ErrNotAuthorized
			}
			return mySigningKey, nil
		})

		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			if claims["role"] == "admin" {

				r.Header.Set("Role", "admin")
				handler.ServeHTTP(w, r)
				return

			} else if claims["role"] == "user" {

				r.Header.Set("Role", "user")
				handler.ServeHTTP(w, r)
				return
			}
		}
		json.NewEncoder(w).Encode(err)
	}
}

func GenerateJWT(email string, password string) (string, error) {
	var mySigningKey = []byte("secretKey")
	token := jwt.New(jwt.SigningMethodHS256)
	claims := token.Claims.(jwt.MapClaims)

	claims["authorized"] = true
	claims["email"] = email
	tokenString, err := token.SignedString(mySigningKey)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
