package handler

import (
	"errors"
	"net/http"
	"strconv"

	"library/model"
	"library/response"
	"library/service"

	"github.com/gin-gonic/gin"
)

type Bookhandler struct {
	repo *service.Bookservice
}

func NewBookhandler(repo *service.Bookservice) *Bookhandler {
	return &Bookhandler{
		repo: repo,
	}
}

type BookRequest struct {
	Title      string `json:"title" binding:"required"`
	Author     string `json:"author" binding:"required"`
	ISBN       string `json:"isbn" binding:"required"`
	TotalCount int    `json:"total_count" binding:"min=1"`
}

// POST /books
func (r *Bookhandler) CreatNewBook(c *gin.Context) {
	var req BookRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Some words are wrong")
		return
	}

	book, err := r.repo.CreatBook(req.Title, req.Author, req.ISBN, req.TotalCount)
	if err != nil {
		response.BadRequest(c, "CreatBook wrong")
		return
	}

	response.Created(c, "Creat book successfully", book)
}

func (r *Bookhandler) FindAllBooks(c *gin.Context) {
	books, err := r.repo.FindAll()
	if err != nil {
		response.BadRequest(c, "FindAllBooks wrong")
		return
	}
	response.Success(c, "Find all books successfully", books)
}

func (r *Bookhandler) Findbyid(c *gin.Context) {

	ids := c.Param("id")

	id, err := strconv.ParseUint(
		ids,
		10,
		strconv.IntSize,
	)

	if err != nil || id == 0 {
		response.BadRequest(c, "ID is wrong")
		return
	}

	book, err := r.repo.Findbyid(uint(id))
	if errors.Is(err, service.ErrBookNotFound) {
		response.Fail(c, http.StatusNotFound, "Book is not found")
		return
	}
	if err != nil {
		response.BadRequest(c, "Error with the Book")
		return
	}
	response.Success(c, "Found book successfully", book)

}

func (r *Bookhandler) Findbytitle(c *gin.Context) {
	title := c.Query("title")
	if title == "" {
		response.Fail(c, http.StatusNotFound, "Title can not empty")
		return
	}

	book, err := r.repo.Findbytitle(title)

	if errors.Is(err, service.ErrBookNotFound) {
		response.Fail(c, http.StatusNotFound, "Book is not found")
		return
	}
	if err != nil {
		response.BadRequest(c, "Error with the Book")
		return
	}
	response.Success(c, "Found book successfully", book)
}

func (r *Bookhandler) Findbyauthor(c *gin.Context) {
	author := c.Query("author")
	if author == "" {
		response.Fail(c, http.StatusNotFound, "Author can not empty")
		return
	}

	book, err := r.repo.Findbyauthor(author)

	if errors.Is(err, service.ErrBookNotFound) {
		response.Fail(c, http.StatusNotFound, "Book is not found")
		return
	}
	if err != nil {
		response.BadRequest(c, "Error with the Book")
		return
	}
	response.Success(c, "Found books successfully", book)
}

func (r *Bookhandler) Upadate(c *gin.Context) {
	var req BookRequest

	Id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		strconv.IntSize,
	)
	if err != nil || Id == 0 {
		response.BadRequest(c, "ID is wrong")
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Some words are wrong")
		return
	}

	book, err := r.repo.Upadate(uint(Id), req.Title, req.Author, req.ISBN, req.TotalCount)
	if err != nil {
		response.BadRequest(c, "Update Book wrong")
		return
	}
	response.Success(c, "Update Book successfully", book)
}

func (r *Bookhandler) Delete(c *gin.Context) {
	Id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		strconv.IntSize,
	)
	if err != nil || Id == 0 {
		response.BadRequest(c, "ID is wrong")
		return
	}

	err = r.repo.Delete(uint(Id))
	if err != nil {
		response.BadRequest(c, "Delete fail")
		return
	}

	response.Success(c, "Delete successfully", nil)

}

func (r *Bookhandler) Searchbytitle(c *gin.Context) {
	title := c.Query("title")
	if title == "" {
		response.Fail(c, http.StatusNotFound, "Title can not empty")
		return
	}

	book, err := r.repo.Searchbytitle(title)

	if errors.Is(err, service.ErrBookNotFound) {
		response.Fail(c, http.StatusNotFound, "Book is not found")
		return
	}
	if err != nil {
		response.BadRequest(c, "Error with the Book")
		return
	}
	response.Success(c, "Found book successfully", book)
}

func (r *Bookhandler) UpdateBookStatus(c *gin.Context) {
	id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		strconv.IntSize,
	)
	if err != nil || id == 0 {
		response.BadRequest(c, "ID must be type uint")
		return
	}

	var req struct {
		Status *int `json:"status" binding:"required,oneof=0 1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "please input status")
		return
	}

	err = r.repo.UpdateBookStatus(uint(id), *req.Status)
	if errors.Is(err, service.ErrBookNotFound) {
		response.Fail(c, http.StatusNotFound, "Book not exists")
		return
	}
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "Fail change book status")
		return
	}
	response.Success(c, "Change successfully", gin.H{"id": id, "status": *req.Status})
}

func (r *Bookhandler) QueryBooks(isAdmin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !isAdmin && c.Request.URL.RawQuery == "" {
			r.FindAllBooks(c)
			return
		}

		var req model.BookQuery
		if err := c.ShouldBindQuery(&req); err != nil {
			response.BadRequest(c, "The querying words are wrong ")
			return
		}
		if req.MinCount != nil && req.MaxCount != nil && *req.MinCount > *req.MaxCount {
			response.BadRequest(c, "The mincount should't be bigger than maxcount")
			return
		}

		books, total, err := r.repo.QueryBooks(req, isAdmin)
		if err != nil {
			response.Fail(c, http.StatusInternalServerError, "Query fail")
			return
		}
		response.Success(c, "Query successfully", gin.H{
			"total":     total,
			"page":      req.Page,
			"page_size": req.PageSize,
			"list":      books,
		})
	}
}
