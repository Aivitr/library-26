package repository
import"gorm.io/gorm"

var db *gorm.DB

func Init(m *gorm.DB) {
    db = m
}