package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"mybook/models"
	"net/http"
	"strconv"
	"strings"
	"time"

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
	validToken, err := GenerateJWT(authUser.ID, authUser.Email, authUser.Name)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var token models.Token
	token.Email = authUser.Email
	token.TokenString = validToken
	token.UserID = authUser.ID
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(token)
}

func Authorize(handler http.HandlerFunc) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header["Authorization"] == nil {
			http.Error(w, "token is empty", http.StatusBadRequest)
			return
		}
		var mySigningKey = []byte(secretKey)
		reqToken := r.Header.Get("Authorization")
		tokenString := strings.Split(reqToken, "Bearer ")[1]
		fmt.Printf("token string %s", tokenString)
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, ErrNotAuthorized
			}
			return mySigningKey, nil
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			fmt.Printf("claims[UserID]: %s", claims["UserID"])
			id, ok := claims["UserID"].(string)
			if ok {
				r.Header.Set("UserID", id)
				handler.ServeHTTP(w, r)
				return
			} else {
				http.Error(w, "Failed to parse jwt token", http.StatusForbidden)
			}
		} else {
			http.Error(w, "Invalid Token", http.StatusForbidden)
		}
	}
}

func GenerateJWT(id uint, email string, password string) (string, error) {
	var mySigningKey = []byte(secretKey)
	token := jwt.New(jwt.SigningMethodHS256)
	claims := token.Claims.(jwt.MapClaims)

	claims["authorized"] = true
	claims["email"] = email
	claims["UserID"] = strconv.FormatUint(uint64(id), 10)
	claims["issuedAt"] = time.Now()

	token.Claims = claims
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
