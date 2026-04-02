package dao

import (
	"encoding/json"
	"fmt"
	"gorm.io/gorm"
	"gorm_homework/model"
)

// CreateTableAndInitData 初始化表和填入数据
func CreateTableAndInitData(db *gorm.DB) {
	if err := db.AutoMigrate(&model.User{}, &model.Post{}, &model.Comment{}); err != nil {
		fmt.Printf("auto migrate:: %v\n", err)
	}

	u := model.User{
		Name:  "Alice",
		Email: "alice@example.com",
		Posts: []model.Post{
			{
				Title:         "文章1",
				Content:       "内容1",
				CommentNumber: 0,
				Status:        "无评论",
			},
			{
				Title:         "文章2",
				Content:       "内容2",
				CommentNumber: 2,
				Status:        "有评论",
				Comments: []model.Comment{
					{
						CommentContent: "评论内容1",
					},
					{
						CommentContent: "评论内容2",
					},
				},
			},
		},
	}

	if err := db.Session(&gorm.Session{FullSaveAssociations: true}).Create(&u).Error; err != nil {
		fmt.Printf("seed user: : %v\n", err)
	}
}

// SelectAll 查询用户的所有文章和评论
func SelectAll(db *gorm.DB) {
	var result model.User

	// 查用户 + 所有文章 + 每篇文章的所有评论（嵌套预加载）
	err := db.Preload("Posts.Comments").First(&result).Error
	if err != nil {
		fmt.Printf("查询失败: %v\n", err)
	}
	data, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println("完整用户信息（含文章+评论）：")
	fmt.Println(string(data))
}

type PostCommentCount struct {
	PostID uint
	Count  int64
}

// SelectMostCommentPost 查询最多评论的文章
func SelectMostCommentPost(db *gorm.DB) {
	var result PostCommentCount
	db.Model(&model.Comment{}).
		Select("post_id,COUNT(*) as count").
		Group("post_id").
		Order("count DESC").
		Limit(1).Find(&result)

	var p model.Post
	err := db.Preload("Comments").Where("id = ?", result.PostID).First(&p).Error
	if err != nil {
		fmt.Println("查询帖子失败:", err)
	}

	data, _ := json.MarshalIndent(p, "", "  ")
	fmt.Println("查询最多评论的文章含有评论：")
	fmt.Println(string(data))

}

// AddPost 新增文章,钩子函数自动在文章数量+1
func AddPost(db *gorm.DB) {
	p := model.Post{
		UserID:        1,
		Title:         "文章3",
		Content:       "内容3",
		Status:        "无评论",
		CommentNumber: 0,
	}

	err := db.Create(&p).Error
	if err != nil {
		println("保存失败")
	}
	println("保存成功")
}

// DeleteComment 删除评论 同时钩子函数 文章评论数量-1
func DeleteComment(db *gorm.DB) {
	var c model.Comment
	db.Where("id = ?", 2).First(&c)

	db.Delete(&c)
}
