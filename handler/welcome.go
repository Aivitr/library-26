package handler

import (
	"library/response"

	"github.com/gin-gonic/gin"
)

func Health(c *gin.Context) {

	response.Success(c, "library backend is running", gin.H{"status": "ok"})

}

func Welcome(c *gin.Context) {
	response.Success(c, "welcome to the library", nil)
}
