package router

import (
<<<<<<< HEAD
	"library/handler"

	"github.com/gin-gonic/gin"
)

func Router() *gin.Engine {
	r := gin.Default()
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
	return r
}
=======
	"crypto/subtle"
	"net/http"
	"os"

	"library/handler"
	"library/repository"
	"library/response"
	"library/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Setup(db *gorm.DB) *gin.Engine {
	r := gin.Default()
	r.GET("/welcome", handler.Welcome)
	//初始化
	book_repository := repository.NewBookrepository(db)
	book_service := service.NewBookservice(book_repository)
	book_handler := handler.NewBookhandler(book_service)

	//图书路由  /books
	books := r.Group("/books")

	books.POST("", book_handler.CreatNewBook) //	POST/books

	books.GET("", book_handler.QueryBooks(false))   // GET /books or /books?keyword=三体&page=1
	// 究极搜索 模糊 分页总数 库存大于小于 等等
	books.GET("/id/:id", book_handler.Findbyid)      //  GET /books/id/1
	books.GET("/title", book_handler.Findbytitle)    // GET /books/title?title=XXX
	books.GET("/author", book_handler.Findbyauthor)  // GET /books/author?author=XXX
	books.GET("/search", book_handler.Searchbytitle) // GET  /books/search?title=

	books.PUT("/:id", book_handler.Upadate) //  /books/1

	books.DELETE("/:id", book_handler.Delete) //  /books/1

	// 管理员/admin
	adminBooks := r.Group("/admin/books", requireBookAdmin)
	adminBooks.GET("", book_handler.QueryBooks(true)) // /admin/books?status=0
	adminBooks.PATCH("/:id/status", book_handler.UpdateBookStatus)

	return r
}

// BOOK_ADMIN_TOKEN，请求头使用 Authorization: Bearer <令牌>。
func requireBookAdmin(c *gin.Context) {
	token := os.Getenv("BOOK_ADMIN_TOKEN")
	if token == "" {
		response.Fail(c, http.StatusServiceUnavailable, "Token empty")
		return
	}
	auth := c.GetHeader("Authorization")
	if subtle.ConstantTimeCompare([]byte(auth), []byte("Bearer "+token)) != 1 {
		response.Fail(c, http.StatusUnauthorized, "Token out of time")
		return
	}
	c.Next()
}
>>>>>>> book
