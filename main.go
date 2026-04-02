package main

import "gorm_homework/config"
import "gorm_homework/dao"

func main() {
	db := config.InitDB()
	//初始化 表和数据
	//	dao.CreateTableAndInitData(db)

	//查询所有
	//	dao.SelectAll(db)

	//查询最多评论的文章
	//	dao.SelectMostCommentPost(db)

	//新增文章,钩子函数自动在文章数量+1
	//dao.AddPost(db)

	//删除评论 同时钩子函数 文章评论数量-1
	dao.DeleteComment(db)
}
