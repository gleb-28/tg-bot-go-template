package repo

import (
	"errors"
	"tgbotgotemplate/models"

	"gorm.io/gorm"
)

type UserRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) TryGet(userID int64) (*models.User, bool, error) {
	var user models.User
	err := r.db.Preload("Items").
		Where("telegram_id = ?", userID).
		First(&user).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	return &user, true, nil
}

func (r *UserRepo) Upsert(user *models.User) error {
	return r.db.Where("telegram_id = ?", user.TelegramID).
		Assign(user).
		FirstOrCreate(user).
		Error
}
