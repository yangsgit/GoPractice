package main

import (
	"fmt"
	"mybook/models"

	_ "github.com/lib/pq"
)

const (
	host     = "localhost"
	port     = 5432
	user     = "I553294"
	password = "any_password"
	dbname   = "lenslocked"
)

func main() {
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)
	services, err := models.NewServices(psqlInfo)
	if err != nil {
		panic(err)
	}
	defer services.User.Close()
	defer services.Book.Close()

	services.Book.AutoMigrate()
	services.User.AutoMigrate()
}
