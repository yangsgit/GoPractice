package models

import "github.com/jinzhu/gorm"

type Subscribe struct {
	gorm.Model
	Author uint `gorm:"index:relation_index, unique"`
	Reader uint `gorm:"index:relation_index, unique"`
}

func (ss *SubscribeService) Create(subscribe *Subscribe) error {
	return ss.db.Create(subscribe).Error
}

func (ss *SubscribeService) Delete(subscribe *Subscribe) error {
	err := ss.db.Where("author = ?", subscribe.Author).Where("reader = ?", subscribe.Reader)
	return err.Error
}

func (ss *SubscribeService) FindAllReaders(author uint) []Subscribe {
	var relations []Subscribe
	ss.db.Where("author = ?", author).Find(&relations)
	return relations
}

func (ss *SubscribeService) Close() error {
	err := ss.db.Close()
	return err
}

func (ss *SubscribeService) AutoMigrate() error {
	err := ss.db.AutoMigrate(&Subscribe{}).Error
	return err
}
