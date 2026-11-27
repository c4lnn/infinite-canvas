package repository

import (
	"errors"

	"github.com/tigerowo/infinite-canvas/model"
	"gorm.io/gorm"
)

func ListUserSub2APIKeys(userID string) ([]model.UserSub2APIKey, error) {
	db, err := DB()
	if err != nil {
		return nil, err
	}
	var keys []model.UserSub2APIKey
	err = db.Where("user_id = ?", userID).Order("key_id asc").Find(&keys).Error
	return keys, err
}

func GetUserSub2APIKey(userID string, keyID int64) (model.UserSub2APIKey, bool, error) {
	db, err := DB()
	if err != nil {
		return model.UserSub2APIKey{}, false, err
	}
	var item model.UserSub2APIKey
	err = db.Where("user_id = ? AND key_id = ?", userID, keyID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.UserSub2APIKey{}, false, nil
	}
	return item, err == nil, err
}

func GetUserSub2APIState(userID string) (model.UserSub2APIState, bool, error) {
	db, err := DB()
	if err != nil {
		return model.UserSub2APIState{}, false, err
	}
	var state model.UserSub2APIState
	err = db.Where("user_id = ?", userID).First(&state).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.UserSub2APIState{UserID: userID}, false, nil
	}
	return state, err == nil, err
}

func WithSub2APITransaction(fn func(tx *gorm.DB) error) error {
	db, err := DB()
	if err != nil {
		return err
	}
	return db.Transaction(fn)
}
