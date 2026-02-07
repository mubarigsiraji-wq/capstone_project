package repository

import (
	"time"

	"github.com/Mubarik-Siraji/capstone-project/models"
	"gorm.io/gorm"
)

type UserRepo struct {
	DB *gorm.DB
}

func RegisterUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{
		DB: db,
	}
}

func (repo *UserRepo) CreateUser(data models.User) error {
	return repo.DB.Create(&data).Error

}

func (repo *UserRepo) GetUserByEmail(email string) (models.User, error) {
	var user models.User
	err := repo.DB.Where("email_address =?", email).First(&user).Error
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}

func (repo *UserRepo) UpdateLastLogin(userID int)error  {
	// err := repo.DB.Model(&models.User{}).Update("Last_Login_at",time.Now()).Error
	err:= repo.DB.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
	"Last_Login_at": time.Now(),
	}).Error
	if err != nil {
		return err
	}
	return nil
}