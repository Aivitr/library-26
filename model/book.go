package model

import "time"

type Book struct {
    ID             uint      `json:"id" gorm:"primaryKey"`
    Title          string    `json:"title" gorm:"size:200;not null"`
    Author         string    `json:"author" gorm:"size:100;not null"`
    ISBN           string    `json:"isbn" gorm:"size:20;uniqueIndex;not null"`
    TotalCount     int       `json:"total_count" gorm:"not null;default:0"`
    AvailableCount int       `json:"available_count" gorm:"not null;default:0"`
    Status         int       `json:"status" gorm:"not null;default:1;index"`
    CreatedAt      time.Time `json:"created_at"`
    UpdatedAt      time.Time `json:"updated_at"`
}

const (
    BookOffline = 0 // 下架，普通读者不可见
    BookOnline  = 1 // 上架
)

type BookQuery struct {
    ID        *uint  `form:"id" binding:"omitempty,gt=0"`
    ISBN      string `form:"isbn"`
    Keyword   string `form:"keyword"`
    Title     string `form:"title"`
    Author    string `form:"author"`
    Status    *int   `form:"status" binding:"omitempty,oneof=0 1"`
    Available *bool  `form:"available"` 
    MinCount  *int   `form:"min_count" binding:"omitempty,gte=0"`
    MaxCount  *int   `form:"max_count" binding:"omitempty,gte=0"`
    Sort      string `form:"sort" binding:"omitempty,oneof=newest oldest stock_desc stock_asc"`
    Page      int    `form:"page,default=1" binding:"min=1,max=1000000"`
    PageSize  int    `form:"page_size,default=10" binding:"min=1,max=100"`
}
