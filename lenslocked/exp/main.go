package main

import (
	"fmt"

	"github.com/YangLi/lenslocked/models"

	_ "github.com/jinzhu/gorm/dialects/postgres"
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
	us, err := models.NewUserService(psqlInfo)
	if err != nil {
		panic(err)
	}
	// user := models.User{
	// 	Name:  "Michael Scott",
	// 	Email: "michael@dundermifflin.com",
	// }
	// if err := us.Create(&user); err != nil {
	// 	panic(err)
	// }
	defer us.Close()
	// us.DestructiveReset()
	user, _ := us.ByID(1)

	if err != nil {
		panic("error getting the user")
	}
	fmt.Println(user)
}
