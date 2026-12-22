package repository

import (
	"errors"
	"gorm.io/gorm"
	"library/model"
	"time"
)

var ErrBookUnavailable = errors.New("图书不存在、已下架或库存不足")
var ErrRecordNotFound = errors.New("借阅记录不存在或已经归还")

func BorrowBook(record *model.BorrowRecord) error {

	return db.Transaction(func(tx *gorm.DB) error {

		// 第一步：仅允许借阅已上架且有可借库存的图书，借出后可借数量减一。
		result := tx.Model(&model.Book{}).
			Where("id = ? AND status = ? AND available_count > 0", record.BookID, model.BookOnline).
			Update("available_count", gorm.Expr("available_count - 1"))

		if result.Error != nil {
			return result.Error
		}

		// 第二步：判断是否成功扣减库存
		if result.RowsAffected == 0 {
			return ErrBookUnavailable
		}

		// 第三步：创建借阅记录
		err := tx.Create(record).Error

		if err != nil {
			return err
		}

		return nil
	})
}

func ReturnBook(userID uint, recordID uint) error {

	return db.Transaction(func(tx *gorm.DB) error {

		// 第一步：更新归还时间
		result := tx.Model(&model.BorrowRecord{}).
			Where(
				"id = ? AND user_id = ? AND return_at IS NULL",
				recordID, userID,
			).
			Update("return_at", time.Now())

		if result.Error != nil {
			return result.Error
		}

		// 第二步：判断是否存在有效借阅记录
		if result.RowsAffected == 0 {
			return ErrRecordNotFound
		}

		// 第三步：查询借阅记录，获取书籍ID
		var record model.BorrowRecord

		err := tx.First(&record, recordID).Error

		if err != nil {
			return err
		}

		// 下架不影响还书。若库存异常，整个事务回滚，避免借阅记录和库存不一致。
		result = tx.Model(&model.Book{}).
			Where("id = ? AND available_count < total_count", record.BookID).
			Update("available_count", gorm.Expr("available_count + 1"))

		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return errors.New("归还库存失败")
		}

		return nil
	})
}

func GetCurrentBorrows(userID uint) ([]model.BorrowRecord, error) {
	var records []model.BorrowRecord

	result := db.Where(
		"user_id = ? AND return_at IS NULL", userID,
	).Order("borrow_at DESC").Find(&records)

	return records, result.Error
}

func GetHistoryBorrows(userID uint) ([]model.BorrowRecord, error) {
	var records []model.BorrowRecord

	result := db.Where(
		"user_id = ? AND return_at IS NOT NULL", userID,
	).Order("return_at DESC").Find(&records)

	return records, result.Error
}
