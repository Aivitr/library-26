package service

import (
	"errors"
	"fmt"
	"strings"

	"library/model"
	"library/repository"
)

type Bookservice struct {
	repo *repository.Bookrepository
}

func NewBookservice(repo *repository.Bookrepository) *Bookservice {
	return &Bookservice{
		repo: repo,
	}
}

func (c *Bookservice) CreatBook(Title string, Author string, ISBN string, TotalCount int) (*model.Book, error) {

	title := strings.TrimSpace(Title)
	author := strings.TrimSpace(Author)
	isbn := strings.TrimSpace(ISBN)

	if title == "" {
		return nil, ErrEmptyTitle
	}
	if author == "" {
		return nil, ErrEmptyAuthor
	}
	if isbn == "" {
		return nil, ErrEmptyISBN
	}
	if TotalCount < 1 {
		return nil, ErrInvalidTotal
	}

	book := &model.Book{
		Title:          title,
		Author:         author,
		ISBN:           isbn,
		TotalCount:     TotalCount,
		AvailableCount: TotalCount,
	}

	err := c.repo.Creat(book)
	if err != nil {
		return book, fmt.Errorf("创建图书失败: %w", err)
	}
	return book, nil
}

func (c *Bookservice) FindAll() ([]model.Book, error) {
	books, err := c.repo.FindAll()
	if err != nil {
		return books, fmt.Errorf("查询图书列表失败: %w", err)
	}
	return books, nil
}

func (c *Bookservice) Findbyid(id uint) (*model.Book, error) {
	book, err := c.repo.Findbyid(id)

	if err != nil {
		return nil, fmt.Errorf("查询图书失败: %w", err)
	}
	if book == nil || book.Status != model.BookOnline {
		return nil, ErrBookNotFound
	}
	return book, nil
}

func (c *Bookservice) Findbytitle(title string) ([]model.Book, error) {
	book, err := c.repo.Findbytitle(title)

	if err != nil {
		return nil, fmt.Errorf("按作者查询图书失败: %w", err)
	}
	if len(book) == 0 {
		return nil, ErrBookNotFound
	}
	return book, nil
}

func (c *Bookservice) Findbyauthor(author string) ([]model.Book, error) {
	book, err := c.repo.Findbyauthor(author)

	if err != nil {
		return nil, fmt.Errorf("按书名查询图书失败: %w", err)
	}
	if len(book) == 0 {
		return nil, ErrBookNotFound
	}
	return book, nil
}

func (c *Bookservice) Upadate(ID uint, Title string, Author string, ISBN string, TotalCount int) (*model.Book, error) {
	title := strings.TrimSpace(Title)
	author := strings.TrimSpace(Author)
	isbn := strings.TrimSpace(ISBN)

	if title == "" {
		return nil, ErrEmptyTitle
	}
	if author == "" {
		return nil, ErrEmptyAuthor
	}
	if isbn == "" {
		return nil, ErrEmptyISBN
	}
	if TotalCount < 1 {
		return nil, ErrInvalidTotal
	}

	book, err := c.repo.Findbyid(ID)
	if err != nil {
		return nil, fmt.Errorf("更新前查询图书失败: %w", err)
	}
	if book == nil {
		return nil, ErrBookNotFound
	}

	newAvailable, err := calculateAvailableCount(
		book.TotalCount,
		book.AvailableCount,
		TotalCount,
	)
	if err != nil {
		return nil, fmt.Errorf("计算图书可借数量失败: %w", err)
	}

	book.Title = title
	book.Author = author
	book.TotalCount = TotalCount
	book.ISBN = isbn
	book.AvailableCount = newAvailable

	err = c.repo.Upadate(book)
	if err != nil {
		return nil, fmt.Errorf("更新图书失败: %w", err)
	}

	return book, nil
}

func (c *Bookservice) Delete(id uint) error {
	book, err := c.repo.Findbyid(id)
	if err != nil {
		return fmt.Errorf("删除前查询图书失败: %w", err)
	}
	if book == nil {
		return ErrBookNotFound
	}

	if book.AvailableCount < book.TotalCount {
		return errors.New("Books are not all back")
	}

	w, err := c.repo.Delete(id)
	if err != nil {
		return fmt.Errorf("删除图书失败: %w", err)
	}
	if w != true {
		return errors.New("delete fail")
	}
	return nil

}

func (c *Bookservice) Searchbytitle(title string) ([]model.Book, error) {
	book, err := c.repo.Searchbytitle(title)

	if err != nil {
		return nil, fmt.Errorf("搜索图书失败: %w", err)
	}
	if len(book) == 0 {
		return nil, ErrBookNotFound
	}
	return book, nil
}

func (c *Bookservice) UpdateBookStatus(id uint, status int) error {
	if status != model.BookOnline && status != model.BookOffline {
		return ErrBookStatus
	}
	found, err := c.repo.UpdateBookStatus(id, status)
	if err != nil {
		return err
	}
	if !found {
		return ErrBookNotFound
	}
	return nil
}

func (c *Bookservice) QueryBooks(q model.BookQuery, isAdmin bool) ([]model.Book, int64, error) {
	if !isAdmin {
		online := model.BookOnline
		q.Status = &online
	}
	q.Title = strings.TrimSpace(q.Title)
	q.Author = strings.TrimSpace(q.Author)
	q.Keyword = strings.TrimSpace(q.Keyword)
	q.ISBN = strings.TrimSpace(q.ISBN)
	return c.repo.QueryBooks(q)
}
