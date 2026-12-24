package repository

import (
	"errors"
	"fmt"
	"strings"

	"library/model"

	"gorm.io/gorm"
)

type Bookrepository struct {
	db *gorm.DB
}

func NewBookrepository(db *gorm.DB) *Bookrepository {
	return &Bookrepository{db: db}
}

func (r *Bookrepository) Creat(book *model.Book) error {
	if err := r.db.Create(book).Error; err != nil {
		return fmt.Errorf("创建图书失败: %w", err)
	}
	return nil
}

// onlineBooks供原有的读者列表、书名和作者查询共用，避免下架后仍能搜到。
// Findbyid用于编辑、删除和管理操作，读者按ID查询时由服务层检查状态。
func (r *Bookrepository) onlineBooks() *gorm.DB {
	return r.db.Where("status = ?", model.BookOnline)
}

func (r *Bookrepository) FindAll() ([]model.Book, error) {
	var books []model.Book
	if err := r.onlineBooks().Find(&books).Error; err != nil {
		return nil, fmt.Errorf("查询图书列表失败: %w", err)
	}
	return books, nil
}

func (r *Bookrepository) Findbyid(id uint) (*model.Book, error) {
	var book model.Book
	err := r.db.First(&book, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("查询图书失败: %w", err)
	}
	return &book, nil
}

func (r *Bookrepository) Findbytitle(title string) ([]model.Book, error) {
	var books []model.Book
	if err := r.onlineBooks().Where("title = ?", title).Find(&books).Error; err != nil {
		return nil, fmt.Errorf("按书名查询图书失败: %w", err)
	}
	return books, nil
}

func (r *Bookrepository) Findbyauthor(author string) ([]model.Book, error) {
	var books []model.Book
	if err := r.onlineBooks().Where("author = ?", author).Find(&books).Error; err != nil {
		return nil, fmt.Errorf("按作者查询图书失败: %w", err)
	}
	return books, nil
}

func (r *Bookrepository) Searchbytitle(title string) ([]model.Book, error) {
	var books []model.Book
	if err := r.onlineBooks().Where("title LIKE ? ESCAPE '!'", bookPattern(title)).Find(&books).Error; err != nil {
		return nil, fmt.Errorf("搜索图书失败: %w", err)
	}
	return books, nil
}

func (r *Bookrepository) Upadate(book *model.Book) error {
	err := r.db.Model(book).Updates(map[string]any{
		"title":           book.Title,
		"author":          book.Author,
		"isbn":            book.ISBN,
		"total_count":     book.TotalCount,
		"available_count": book.AvailableCount,
	}).Error
	if err != nil {
		return fmt.Errorf("更新图书失败: %w", err)
	}
	return nil
}

func (r *Bookrepository) Delete(id uint) (bool, error) {
	res := r.db.Where("id = ? AND available_count = total_count", id).Delete(&model.Book{})
	if res.Error != nil {
		return false, fmt.Errorf("删除图书失败: %w", res.Error)
	}
	return res.RowsAffected > 0, nil
}

func (r *Bookrepository) UpdateBookStatus(id uint, status int) (bool, error) {
	result := r.db.Model(&model.Book{}).Where("id = ?", id).Update("status", status)
	if result.Error != nil {
		return false, fmt.Errorf("更新图书上下架状态失败: %w", result.Error)
	}
	if result.RowsAffected > 0 {
		return true, nil
	}

	book, err := r.Findbyid(id)
	return book != nil, err
}

// 把用户输入的 !、% 和 _ 当成普通字符，只有首尾添加的 % 才用于模糊匹配。
// 所有调用处都要使用相同的 ESCAPE '!'，避免标题、作者和关键词的结果不一致。
var bookLikeEscaper = strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")

func bookPattern(value string) string {
	return "%" + bookLikeEscaper.Replace(value) + "%"
}

func (r *Bookrepository) QueryBooks(q model.BookQuery) ([]model.Book, int64, error) {
	query := r.db.Model(&model.Book{})
	if q.ID != nil {
		query = query.Where("id = ?", *q.ID)
	}
	if q.ISBN != "" {
		query = query.Where("isbn = ?", q.ISBN)
	}
	if q.Status != nil {
		query = query.Where("status = ?", *q.Status)
	}

	if q.Keyword != "" {
		pattern := bookPattern(q.Keyword)
		query = query.Where(
			"(title LIKE ? ESCAPE '!' OR author LIKE ? ESCAPE '!' OR isbn LIKE ? ESCAPE '!')",
			pattern, pattern, pattern,
		)
	}
	if q.Title != "" {
		query = query.Where("title LIKE ? ESCAPE '!'", bookPattern(q.Title))
	}
	if q.Author != "" {
		query = query.Where("author LIKE ? ESCAPE '!'", bookPattern(q.Author))
	}

	if q.Available != nil {
		if *q.Available {
			query = query.Where("available_count > 0")
		} else {
			query = query.Where("available_count = 0")
		}
	}
	if q.MinCount != nil {
		query = query.Where("total_count >= ?", *q.MinCount)
	}
	if q.MaxCount != nil {
		query = query.Where("total_count <= ?", *q.MaxCount)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计图书数量失败: %w", err)
	}

	order := "created_at DESC, id DESC"
	switch q.Sort {
	case "oldest":
		order = "created_at ASC, id ASC"
	case "stock_desc":
		order = "total_count DESC, id DESC"
	case "stock_asc":
		order = "total_count ASC, id ASC"
	}

	var books []model.Book
	offset := (q.Page - 1) * q.PageSize
	if err := query.Order(order).Offset(offset).Limit(q.PageSize).Find(&books).Error; err != nil {
		return nil, 0, fmt.Errorf("组合查询图书失败: %w", err)
	}
	return books, total, nil
}
