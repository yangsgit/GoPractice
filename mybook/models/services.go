package models

import (
	"github.com/jinzhu/gorm"
)

func NewServices(connectionInfo string) (*Services, error) {
	db, err := gorm.Open("postgres", connectionInfo)
	if err != nil {
		return nil, err
	}
	db.LogMode(true)
	bs, bsErr := MainBookService()
	us, usErr := MainUserService()

	if bsErr == nil {
		bsErr = usErr
	}
	return &Services{
		Book: *bs,
		User: *us,
	}, bsErr
}

type Services struct {
	Book BookService
	User UserService
}
