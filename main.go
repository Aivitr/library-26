package main

import (
<<<<<<< HEAD
    "library/model"
    "library/repository"
    "library/router"
    "log"
)

func main() {
    //链接数据库
    db, err := repository.Newsql()
    if err != nil {
        log.Fatal(err)
    }

    err = db.AutoMigrate(&model.Book{})
    if err != nil {
        log.Fatal(err)
    }
    err = db.AutoMigrate(&model.User{})
    if err != nil {
        log.Fatal(err)
    }
    log.Println("MySQL connected successfully!")
    log.Println("Books table created successfully!")
    
    repository.Init(db)//天宇兼容
    
    //启动
    r := router.Setup(db)

    err = r.Run(":8080")
    if err != nil {
        panic(err)
    }
=======
	"library/model"
	"library/repository"
	"library/router"
	"log"
)

func main() {
	//链接数据库
	db, err := repository.Newsql()
	if err != nil {
		log.Fatal(err)
	}

	err = db.AutoMigrate(&model.Book{})
	if err != nil {
		log.Fatal(err)
	}
	log.Println("MySQL connected successfully!")
	log.Println("Books table created successfully!")

	//启动
	r := router.Setup(db)

	err = r.Run(":8080")
	if err != nil {
		panic(err)
	}
>>>>>>> book
}
