package main

import (
	"RemarkLive/backend/server/Tools"
	"RemarkLive/backend/server/image"
	Leave "RemarkLive/backend/server/leaveword"
	"RemarkLive/backend/server/project"
	comment "RemarkLive/backend/server/remark"
	"RemarkLive/backend/server/search"
	"RemarkLive/backend/server/upvote"
	"RemarkLive/backend/server/user"
	"database/sql"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"log"
)

func main() {
	// -----------------------------------------------------连接数据库
	var db *sql.DB
	db, err := sql.Open("mysql", "root:123456@tcp(127.0.0.1:3306)/remarklive")
	if err != nil {
		log.Println("Open mysql failed, err:", err)
	}
	err = db.Ping()
	if err != nil {
		log.Println("Open mysql failed, err:", err)
	}
	//启动服务器
	server := gin.Default()
	server.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	server.Static("/image", "./images")

	user.UseTheUserApiServer(server, db)
	project.UseTheProjectsApiServerse(server, db)
	Leave.UseLeaveMessageApiServer(server, db)
	comment.UseTheCommentApiServer(server, db)
	upvote.UseTheUpvoteApiServer(server, db)
	Tools.UseGroupToolsAPIServer(server, db)
	image.UseImageApiServer(server) //图片工作
	search.UseSearchApiServer(server, db)
	server.Run(":8080")
}
