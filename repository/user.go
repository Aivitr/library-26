package repository

import (
	"errors"

	"library/model"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

var ErrUsernameTaken = errors.New("用户名已存在")

func CreateUser(user *model.User) error {
	err := db.Create(user).Error
	var mysqlErr *mysql.MySQLError
	if errors.Is(err, gorm.ErrDuplicatedKey) || (errors.As(err, &mysqlErr) && mysqlErr.Number == 1062) {
		return ErrUsernameTaken
	}
	return err
}

func UserByName(name string) (model.User, error) {
	var user model.User
	err := db.Where("user_name = ?", name).First(&user).Error
	return user, err
}

func UserByID(id uint) (model.User, error) {
	var user model.User
	err := db.First(&user, id).Error
	return user, err
}

func UpdateNickname(id uint, nickname string) error {
	return db.Model(&model.User{}).Where("id = ?", id).Update("nick_name", nickname).Error
}

// 同时校验旧哈希，防止并发改密覆盖已生效的新密码。
func UpdatePassword(id uint, oldHash, newHash string) error {
	result := db.Model(&model.User{}).
		Where("id = ? AND password_hash = ?", id, oldHash).
		Update("password_hash", newHash)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
