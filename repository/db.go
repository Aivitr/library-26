package repository

import "gorm.io/gorm"

var db *gorm.DB

func Init(m *gorm.DB) {
	db = m
}

// Books 与用户和借阅模块共用 Init 中设置的连接池。
func Books() *Bookrepository {
	return NewBookrepository(db)
}
