package main

import (
	"fmt"
	"mybook/models"

	_ "github.com/lib/pq"
)

func main() {

	ms, err := models.MainService()

	if err != nil {
		panic(err)
	}
	fmt.Println("get the main service")

	err = ms.AutoMigrateAll()
	defer ms.Close()

	// book := models.Book{
	// 	UserID: 3,
	// 	Title:  "test book 5",
	// }

	// err = ms. Create(&book)

	if err != nil {
		panic(err)
	}

	// article := models.Article{
	// 	BookID:  10,
	// 	Title:   "Harry Poter",
	// 	Content: "Harry Poter is good at using broom",
	// }
	// err = ms.Article.Create(&article)

	// if err != nil {
	// 	panic(err)
	// }
}
