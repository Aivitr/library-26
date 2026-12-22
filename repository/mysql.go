package repository

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Newsql 兼容原项目的 .env，也支持直接由系统提供环境变量。
func Newsql() (*gorm.DB, error) {
	// 加载配置文件
	err := godotenv.Load(".env")
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("加载配置文件失败: %w", err)
	}

	// 读取数据库配置
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	name := os.Getenv("DB_NAME")

	// 检查配置是否完整
	if user == "" || password == "" || host == "" || port == "" || name == "" {
		return nil, fmt.Errorf("数据库配置不完整")
	}

	// 拼接数据库连接地址
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, password, host, port, name,
	)

	// 连接数据库
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("数据库连接失败: %w", err)
	}

	return db, nil
}
