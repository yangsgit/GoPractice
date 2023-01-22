package main

import (
	"encoding/json"
	"fmt"
	"mybook/controllers"
	"net/http"

	"github.com/gorilla/mux"
)

func handlerFunc(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "<h1>Welcome to mybook site mybook!</h1>")
}

func testJwt(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "application/json")
	var message Message
	err := json.NewDecoder(request.Body).Decode(&message)
	if err != nil {
		return
	}
	err = json.NewEncoder(writer).Encode(message)
	if err != nil {
		return
	}
}

func AdminIndex(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Role") != "admin" {
		w.Write([]byte("Not authorized."))
		return
	}
	w.Write([]byte("Welcome, Admin."))
}

func UserIndex(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Role") != "user" {
		w.Write([]byte("Not Authorized."))
		return
	}
	w.Write([]byte("Welcome, User."))
}

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/", handlerFunc)
	fmt.Print("the server is running")
	r.HandleFunc("/test-jwt", testJwt)
	r.HandleFunc("/signin", controllers.SignIn)
	r.HandleFunc("/signup", controllers.SignUp)
	r.HandleFunc("/create-book", controllers.Authorize(controllers.CreateBook))
	r.HandleFunc("/delete-book", controllers.Authorize(controllers.DeleteBook))
	r.HandleFunc("/images/{userID:[0-9]+}", controllers.Authorize(controllers.UploadImage))
	r.HandleFunc("/images/{userID}/{imageID}", controllers.DownloadImage)
	http.ListenAndServe("localhost:3000", r)
}

type Message struct {
	Status string `json:"status"`
	Info   string `json:"info"`
}
