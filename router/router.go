package router

import (
	"library/handler"
	"library/repository"
	"library/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)


func Setup(db *gorm.DB) *gin.Engine {
	repository.Init(db)
	return Router()
}


func Router() *gin.Engine {
	r := gin.Default()
	r.GET("/welcome", handler.Welcome)

	user := r.Group("/library/user")
	user.POST("/register", handler.Register)
	user.POST("/login", handler.Login)
	user.POST("/loginOUT", handler.Logout)
	user.PATCH("/profile", handler.AuthMiddleware(), handler.UpdateProfile)
	user.PATCH("/password", handler.AuthMiddleware(), handler.UpdatePassword)

	borrow := r.Group("/api/users/me/borrows", handler.AuthMiddleware())
	borrow.POST("", handler.BorrowBook)
	borrow.POST("/return", handler.ReturnBook)
	borrow.GET("/current", handler.GetCurrentBorrows)
	borrow.GET("/history", handler.GetHistoryBorrows)

	book := handler.NewBookhandler(service.NewBookservice(repository.Books()))
	books := r.Group("/books")
	books.GET("", book.QueryBooks(false))
	books.GET("/id/:id", book.Findbyid)
	books.GET("/title", book.Findbytitle)
	books.GET("/author", book.Findbyauthor)
	books.GET("/search", book.Searchbytitle)

	books.POST("", handler.RequireBookAdmin, book.CreatNewBook)
	books.PUT("/:id", handler.RequireBookAdmin, book.Upadate)
	books.DELETE("/:id", handler.RequireBookAdmin, book.Delete)
	admin := r.Group("/admin/books", handler.RequireBookAdmin)
	admin.GET("", book.QueryBooks(true))
	admin.PATCH("/:id/status", book.UpdateBookStatus)
	return r
}
