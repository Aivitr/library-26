package router

import (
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
