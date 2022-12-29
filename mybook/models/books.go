package models

import (
	"fmt"

	"github.com/jinzhu/gorm"
)

type Book struct {
	gorm.Model
	UserID uint   `gorm:"not_null;index"`
	Title  string `gorm:"not_null"`
}

type BookService struct {
	db *gorm.DB
}

func (bs *BookService) Create(name string) (*Book, error) {
	return nil, nil
}

func (bs *BookService) Delete(book *Book) error {
	return nil
}

func (bs *BookService) Update(book *Book) error {
	return nil
}

func (bs *BookService) FindByID(id string) (*Book, error) {
	return nil, nil
}

func (bs *BookService) FindByName(name string) (*Book, error) {
	return nil, nil
}

func MainBookService() (*BookService, error) {
	const (
		host     = "localhost"
		port     = 5432
		user     = "I553294"
		password = "any_password"
		dbname   = "lenslocked"
	)
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)
	bs, err := NewBookService(psqlInfo)
	return bs, err
}

func NewBookService(connectionInfo string) (*BookService, error) {
	db, err := gorm.Open("postgres", connectionInfo)
	if err != nil {
		return nil, err
	}
	db.LogMode(true)
	return &BookService{
		db: db,
	}, nil
}
