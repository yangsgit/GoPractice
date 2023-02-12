package models

import "github.com/jinzhu/gorm"

type Article struct {
	gorm.Model
	BookID  uint   `gorm:"not_null,index"`
	Title   string `gorm:"not_null"`
	Content string `gorm:"not_null"`
}

func (as *ArticleService) Create(article *Article) error {
	return as.db.Create(article).Error
}

func (bs *ArticleService) Delete(id uint) error {
	article := Article{Model: gorm.Model{ID: id}}
	return bs.db.Unscoped().Delete(article).Error
}

func (as *ArticleService) Update(article *Article) error {
	return as.db.Save(article).Error
}

func (as *ArticleService) SearchByID(ID uint) (*Article, error) {
	var article Article
	err := as.db.Where("ID = ?", ID).First(&article).Error
	return &article, err
}

func (as *ArticleService) SearchByTitle(Title string) (*Article, error) {
	var article Article
	err := as.db.Where("Title = ?", Title).First(&article).Error
	return &article, err
}

func (as *ArticleService) Close() error {
	return as.db.Close()
}

func (as *ArticleService) AutoMigrate() error {
	err := as.db.AutoMigrate(&Article{}).Error
	return err
}
