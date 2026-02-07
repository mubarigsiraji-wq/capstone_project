package repository

import (
	"github.com/Mubarik-Siraji/capstone-project/models"
	"gorm.io/gorm"
)

type Classrepo struct {
	DB *gorm.DB
}

func NewClassRepo(db *gorm.DB) *Classrepo {
	return &Classrepo{
		DB: db,
	}
}

func (r *Classrepo) CreateClass(data models.Class) error {
	return r.DB.Create(&data).Error
}


func(r *Classrepo) FindAll() ([]models.Class, error) {
	var classes []models.Class
	err := r.DB.Find(&classes).Error
   if err!= nil {
		return nil, err

	
   } 
   return classes, nil
}


func(r *Classrepo) FindByID(id uint) (models.Class, error) {
	var class models.Class
	err := r.DB.Where("id = ?", id).First(&class).Error
	if err != nil {
		return models.Class{}, err
	}
	return class, nil
}