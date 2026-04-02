package model

import (
	"gorm.io/gorm"
	"time"
)

type Comment struct {
	ID             uint
	PostId         uint   // Foreign key to post
	CommentContent string `gorm:"size:64"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (c *Comment) AfterDelete(tx *gorm.DB) (err error) {
	err = tx.Model(&Post{}).
		Where("id = ?", c.PostId).
		Updates(map[string]any{
			// 评论数量 -1
			"comment_number": gorm.Expr("comment_number - ?", 1),
		}).Error

	if err != nil {
		return
	}
	var post Post
	tx.Model(&Post{}).Where("id = ?", c.PostId).First(&post)
	if post.CommentNumber == 0 {
		err = tx.Model(&Post{}).Where("id = ?", c.PostId).
			UpdateColumn("status", "无评论").Error
	}
	return
}
