// package services

// import (
// 	"mybook/models"

// 	"github.com/jinzhu/gorm"
// )

// func NewServices(connectionInfo string) (*Services, error) {
// 	db, err := gorm.Open("postgres", connectionInfo)
// 	if err != nil {
// 		return nil, err
// 	}
// 	db.LogMode(true)
// 	bs, bsErr := models.MainBookService()
// 	us, usErr := models.MainUserService()

// 	if bsErr == nil {
// 		bsErr = usErr
// 	}
// 	return &Services{
// 		Book: *bs,
// 		User: *us,
// 	}, bsErr
// }

// type Services struct {
// 	Book models.BookService
// 	User models.UserService
// }
