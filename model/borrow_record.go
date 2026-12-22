package model

import "time"

type BorrowRecord struct {
    ID         uint       `gorm:"primaryKey" json:"id"`
    UserID     uint       `gorm:"not null;index" json:"user_id"`
    BookID     uint       `gorm:"not null" json:"book_id"`
    BorrowAt   time.Time  `gorm:"not null" json:"borrow_at"`
    DueAt      time.Time  `gorm:"not null" json:"due_at"`
    ReturnAt   *time.Time `json:"return_at"`
    IsOverdue  bool       `gorm:"-" json:"is_overdue"`
}