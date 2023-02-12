package models

import (
	"fmt"

	"github.com/jinzhu/gorm"
)

type Services struct {
	User      UserService
	Book      BookService
	Article   ArticleService
	Subscribe SubscribeService
}

type UserService struct {
	db *gorm.DB
}

type BookService struct {
	db *gorm.DB
}

type ArticleService struct {
	db *gorm.DB
}

type SubscribeService struct {
	db *gorm.DB
}

func MainService() (*Services, error) {
	const (
		host     = "localhost"
		port     = 5432
		user     = "yangli"
		password = "any_password"
		dbname   = "lenslocked"
	)
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := gorm.Open("postgres", psqlInfo)
	if err != nil {
		return nil, err
	}
	db.LogMode(true)

	dbServices := &Services{
		User:      UserService{db},
		Article:   ArticleService{db},
		Book:      BookService{db},
		Subscribe: SubscribeService{db},
	}

	return dbServices, err
}

func (ss *Services) Close() error {
	err := ss.Article.Close()
	if err != nil {
		return err
	}
	err = ss.Book.Close()
	if err != nil {
		return err
	}
	err = ss.User.Close()
	if err != nil {
		return err
	}
	err = ss.Subscribe.Close()
	if err != nil {
		return err
	}
	return nil
}

func (ss *Services) AutoMigrateAll() error {
	fmt.Println("start to migrate...")

	err := ss.User.AutoMigrate()
	if err != nil {
		return err
	}
	err = ss.Book.AutoMigrateBook()
	if err != nil {
		return err
	}
	// err = ss.Subscribe.AutoMigrate()
	// if err != nil {
	// 	return err
	// }
	err = ss.Article.AutoMigrate()
	if err != nil {
		return err
	}
	fmt.Println("article migration is done")
	fmt.Print("Sucessfully Migrated!")
	return nil
}
