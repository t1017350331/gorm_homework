package model

import (
	"gorm.io/gorm"
	"time"
)

type Post struct {
	ID            uint
	UserID        uint   // Foreign key to user
	Title         string `gorm:"size:64"`
	Content       string `gorm:"size:64"`
	Status        string `gorm:"size:64"`
	CommentNumber int64
	Comments      []Comment // Has Many: One Post has many comment
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// AfterCreate 文章创建成功后执行
// 功能：自动给对应用户的 PostNumber + 1
func (p *Post) AfterCreate(tx *gorm.DB) (err error) {
	// 更新用户表：文章数量 +1
	err = tx.Model(&User{}).
		Where("id = ?", p.UserID).
		UpdateColumn("post_number", gorm.Expr("post_number + ?", 1)).Error
	return
}
