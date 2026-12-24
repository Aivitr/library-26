package handler

import (
	"errors"
	"github.com/gin-gonic/gin"
	"library/service"
)

func BorrowBook(c *gin.Context) {


	userID := c.GetUint("user_id")

	if userID == 0 {
		c.JSON(401, gin.H{
			"message": "请先登录",
		})
		return
	}


	var req service.BorrowRequest

	err := c.ShouldBindJSON(&req)

	if err != nil {
		c.JSON(400, gin.H{
			"message": "JSON解析错误",
		})
		return
	}

	if req.BookID == 0 {
		c.JSON(400, gin.H{
			"message": "书籍ID不能为空",
		})
		return
	}


	record, err := service.BorrowBook(userID, req.BookID)

	if err != nil {

		if errors.Is(err, service.ErrBookUnavailable) {
			c.JSON(409, gin.H{
				"message": "图书不存在、已下架或库存不足",
			})
			return
		}

		c.JSON(500, gin.H{
			"message": "借书失败，服务器内部错误",
		})
		return
	}

	c.JSON(201, gin.H{
		"message": "借书成功",
		"data":    record,
	})
}

func ReturnBook(c *gin.Context) {

	userID := c.GetUint("user_id")

	if userID == 0 {
		c.JSON(401, gin.H{
			"message": "请先登录",
		})
		return
	}

	var req service.ReturnRequest

	err := c.ShouldBindJSON(&req)

	if err != nil {
		c.JSON(400, gin.H{
			"message": "JSON解析错误",
		})
		return
	}

	if req.RecordID == 0 {
		c.JSON(400, gin.H{
			"message": "借阅记录ID不能为空",
		})
		return
	}

	err = service.ReturnBook(userID, req.RecordID)

	if err != nil {

		if errors.Is(err, service.ErrRecordNotFound) {
			c.JSON(404, gin.H{
				"message": "借阅记录不存在或已经归还",
			})
			return
		}

		c.JSON(500, gin.H{
			"message": "还书失败，服务器内部错误",
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "还书成功",
	})
}

func GetCurrentBorrows(c *gin.Context) {
	userID := c.GetUint("user_id")

	if userID == 0 {
		c.JSON(401, gin.H{
			"message": "请先登录",
		})
		return
	}

	records, err := service.GetCurrentBorrows(userID)

	if err != nil {
		c.JSON(500, gin.H{
			"message": "获取当前借阅记录失败",
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "获取当前借阅记录成功",
		"data":    records,
	})
}

func GetHistoryBorrows(c *gin.Context) {
	userID := c.GetUint("user_id")

	if userID == 0 {
		c.JSON(401, gin.H{
			"message": "请先登录",
		})
		return
	}

	records, err := service.GetHistoryBorrows(userID)

	if err != nil {
		c.JSON(500, gin.H{
			"message": "获取历史借阅记录失败",
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "获取历史借阅记录成功",
		"data":    records,
	})
}
