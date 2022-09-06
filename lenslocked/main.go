package main

import (
	"net/http"
	"text/template"

	"github.com/gorilla/mux"
)

var homeTemplate *template.Template
var contactTemplate *template.Template

func home(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	if err := homeTemplate.Execute(w, nil); err != nil {
		panic(err)
	}
}

func contact(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	if err := contactTemplate.Execute(w, nil); err != nil {
		panic(err)
	}
}

// func homeHandler(w http.ResponseWriter, r *http.Request) {
// 	var err error
//   	homeTemplate, err = template.ParseFiles("views/home.gohtml")
//   	if err != nil {
//     	panic(err)
//   	}
// 	w.Header().Set("Content-Type", "text/html")
//   	if err := homeTemplate.Execute(w, nil); err != nil {
//    	 	panic(err)
//  	}
// }

// func contactHandler(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "text/html; charset=utf-8")
// 	fmt.Fprint(w, "<h1>Contact Page</h1><p>To get int touch, email me at <a href=\"mailto:jon@calhoun.io\">jon@calhoun.io</a></p>.")
// }

func main() {
	var err error
	homeTemplate, err = template.ParseFiles(
		"views/home.gohtml",
	)
	if err != nil {
		panic(err)
	}
	r := mux.NewRouter()
	r.HandleFunc("/", home)
	r.HandleFunc("/contact", contact)
	http.ListenAndServe(":3000", r)
}
