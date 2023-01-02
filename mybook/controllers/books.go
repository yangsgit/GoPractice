package controllers

import (
	"encoding/json"
	"fmt"
	"mybook/models"
	"net/http"
	"strconv"
)

// /create-book
func CreateBook(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("UserID")
	ss, err := models.MainService()
	bs := ss.Book
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer bs.Close()
	var book models.Book
	err = json.NewDecoder(r.Body).Decode(&book)
	if err != nil {

		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	authorized := strconv.FormatUint(uint64(book.UserID), 10) == userID
	fmt.Printf("userID from token %s", userID)
	if !authorized {
		http.Error(w, ErrMsgNoAuthorized, http.StatusForbidden)
		return
	}
	err = bs.Create(&book)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Printf("%+v\n", book)
	json.NewEncoder(w).Encode(book)
}

func DeleteBook(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("UserID")
	ss, err := models.MainService()
	bs := ss.Book
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer bs.Close()
	var book models.Book
	err = json.NewDecoder(r.Body).Decode(&book)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	authorized := strconv.FormatUint(uint64(book.UserID), 7) == userID
	if !authorized {
		http.Error(w, ErrMsgNoAuthorized, http.StatusForbidden)
		return
	}
	err = bs.Delete(&book)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(book)
}

func UpdateBook(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("UserID")
	ss, err := models.MainService()
	bs := ss.Book
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer bs.Close()
	var book models.Book
	err = json.NewDecoder(r.Body).Decode(&book)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	authorized := strconv.FormatUint(uint64(book.UserID), 7) == userID
	if !authorized {
		http.Error(w, ErrMsgNoAuthorized, http.StatusForbidden)
		return
	}
	err = bs.Update(&book)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(book)
}
