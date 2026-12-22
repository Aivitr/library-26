// 仅用于在本机独立联调用户与借阅接口。
package main

import (
	"log"
	"net"
	"os"

	"library/model"
	"library/repository"
	"library/router"

	driver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	port := os.Getenv("LIBRARY_TEST_PORT")
	password := os.Getenv("MYSQL_ROOT_PASSWORD")
	if port == "" || password == "" {
		log.Fatal("请设置临时 MySQL 的 LIBRARY_TEST_PORT 和 MYSQL_ROOT_PASSWORD")
	}

	cfg := driver.NewConfig()
	cfg.User, cfg.Passwd = "root", password
	cfg.Net, cfg.Addr = "tcp", net.JoinHostPort("127.0.0.1", port)
	cfg.DBName, cfg.ParseTime = "library_test", true
	db, err := gorm.Open(mysql.Open(cfg.FormatDSN()), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Book{}, &model.BorrowRecord{}); err != nil {
		log.Fatal(err)
	}
	for _, book := range []model.Book{{ID: 1, Stock: 1}, {ID: 2, Stock: 0}} {
		if err := db.FirstOrCreate(&book, book.ID).Error; err != nil {
			log.Fatal(err)
		}
	}
	repository.Init(db)
	log.Fatal(router.Router().Run("127.0.0.1:18591"))
}
