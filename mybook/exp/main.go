package main

import (
	"mybook/models"

	_ "github.com/lib/pq"
)

func main() {

	ms, err := models.MainService()

	if err != nil {
		panic(err)
	}

	// defer ms.Close()
	// ms.AutoMigrateAll()

	// book := models.Book{
	// 	UserID: 3,
	// 	Title:  "test book 5",
	// }

	// err = ms.Create(&book)

	// if err != nil {
	// 	panic(err)
	// }

	article := models.Article{
		BookID:  10,
		Title:   "Harry Poter",
		Content: "Harry Poter is good at using broom",
	}
	err = ms.Article.Create(&article)

	if err != nil {
		panic(err)
	}
}
