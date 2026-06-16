package upvote

import (
	"RemarkLive/backend/server/JWT"
	"database/sql"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

type PraiseDB struct {
	Id  int    `json:"id"`
	Uid string `json:"uid"`
}

// ===========================<数据库操作 Tools>=================
func ThumbsUpTrue(account_a string, pid_a string, db *sql.DB) (err error) {
	_, err = db.Exec("insert into praise(account,pid) values(?,?)", account_a, pid_a)
	return err
}

func ThumbsUpFalse(account_a string, pid_a string, db *sql.DB) (err error) {
	_, err = db.Exec("delete from praise where account = ? and pid = ?", account_a, pid_a)
	return err
}

func InspectWheatherThumbsUp(account_a string, pid_a string, db *sql.DB) (bool, error) {
	var count int
	err := db.QueryRow("select count(*) from praise where account = ? and pid = ?", account_a, pid_a).Scan(&count)
	if err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}
	return false, nil
}

func CountPraise(pid_a string, db *sql.DB) (count int, err error) {
	err = db.QueryRow("select count(*) from praise where pid = ?", pid_a).Scan(&count)
	return count, err
}

//==================================<服务器api>========================

func UseTheUpvoteApiServer(r *gin.Engine, db *sql.DB) {
	r.POST("/api/upvote/add", JWT.AuthMiddleware(), func(c *gin.Context) {
		account := c.PostForm("account")
		Uid := c.PostForm("pid")
		err := ThumbsUpTrue(account, Uid, db)
		if err != nil {
			c.JSON(500, gin.H{
				"code":    500,
				"status":  "error",
				"message": "点赞失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code":    200,
			"status":  "success",
			"message": "点赞成功",
		})

	})
	r.POST("/api/upvote/subtract", JWT.AuthMiddleware(), func(c *gin.Context) {
		account := c.PostForm("account")
		Uid := c.PostForm("pid")
		err := ThumbsUpFalse(account, Uid, db)
		if err != nil {
			c.JSON(500, gin.H{
				"code":    500,
				"status":  "error",
				"message": "取消点赞失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code":    200,
			"status":  "success",
			"message": "取消点赞成功",
		})
	})

	r.POST("/api/upvote/judge", func(c *gin.Context) {
		account := c.PostForm("account")
		Uid := c.PostForm("pid")
		isThumbsUp, err := InspectWheatherThumbsUp(account, Uid, db)
		if err != nil {
			c.JSON(500, gin.H{
				"code":    500,
				"status":  "error",
				"message": "查询失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code":    200,
			"status":  "success",
			"message": "查询成功",
			"data":    isThumbsUp,
		})
	})

	r.POST("/api/upvote/count", func(c *gin.Context) {
		Uid := c.PostForm("pid")
		count, err := CountPraise(Uid, db)
		if err != nil {
			c.JSON(500, gin.H{
				"code":    500,
				"status":  "error",
				"message": "查询失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code":    200,
			"status":  "success",
			"message": "查询成功",
			"data":    count,
		})
	})
}
