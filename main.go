package main

import (
	"library/model"
	"library/repository"
	"library/router"
	"log"
)

func main() {
	db, err := repository.Newsql()
	if err != nil {
		log.Fatal(err)
	}

	if err := db.AutoMigrate(&model.User{}, &model.Book{}, &model.BorrowRecord{}); err != nil {
		log.Fatal(err)
	}
	log.Println("MySQL 连接成功，用户、图书和借阅记录表已就绪")
	if err := router.Setup(db).Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
