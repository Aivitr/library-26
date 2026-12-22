package repository

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Newsql() (*gorm.DB, error) {

	err := godotenv.Load(".env")
	if err != nil {
		return nil, fmt.Errorf("加载.env配置文件失败: %w", err)
	}

	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	Name := os.Getenv("DB_NAME")

	if user == "" || password == "" || host == "" || port == "" || Name == "" {
		return nil, fmt.Errorf("配置文件不完整")
	}
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user,
		password,
		host,
		port,
		Name,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}
	return db, nil
}
