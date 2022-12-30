package models

import (
	"fmt"

	"github.com/jinzhu/gorm"
)

type Book struct {
	gorm.Model
	UserID uint   `gorm:"not_null;index"`
	Title  string `gorm:"not_null;unique"`
}

type BookService struct {
	db *gorm.DB
}

func (bs *BookService) Create(book *Book) error {
	return bs.db.Create(book).Error
}

func (bs *BookService) Delete(book *Book) error {
	return bs.db.Delete(book).Error
}

func (bs *BookService) Update(book *Book) error {
	return bs.db.Save(book).Error
}

func (bs *BookService) FindByID(id string) (*Book, error) {
	var book Book
	err := bs.db.Where("ID = ?", id).First(&book).Error
	return &book, err
}

func (bs *BookService) FindByName(name string) (*Book, error) {
	var book Book
	err := bs.db.Where("name = ?", name).First(&book).Error
	return &book, err
}

func (bs *BookService) Close() error {
	return bs.db.Close()
}

func (bs *BookService) AutoMigrate() error {
	err := bs.db.AutoMigrate(&Book{}).Error
	return err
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
