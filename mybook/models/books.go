package models

import (
	"github.com/jinzhu/gorm"
)

type Book struct {
	gorm.Model
	UserID uint   `gorm:"not_null,index"`
	Title  string `gorm:"not_null"`
}

func (bs *BookService) Create(book *Book) error {
	return bs.db.Create(book).Error
}

func (bs *BookService) Delete(id uint) error {
	book := Book{Model: gorm.Model{ID: id}}
	return bs.db.Unscoped().Delete(book).Error
}

// So far only update title
func (bs *BookService) Update(book *Book) error {
	if err := bs.db.Model(book).Where("id = ?", book.ID).Update("title", book.Title).Error; err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return gorm.ErrRecordNotFound
		}
	}
	return nil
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

func (bs *BookService) AutoMigrateBook() error {
	err := bs.db.AutoMigrate(&Book{}).Error
	return err
}
