package comment

import (
	"RemarkLive/backend/server/JWT"
	"database/sql"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

type RemarkDB struct {
	Id      int    `json:"id"`
	Account string `json:"account"`
	Content string `json:"content"`
	Uid     string `json:"uid"`
}

// ===========================<数据库操作 Tools>=================
// ------------------------评论操作------------
func AddCommentDBTools(comment_a string, account_a string, pid_a string, db *sql.DB) (err error) {
	_, err = db.Exec("insert into comment(account,content,uid) values(?,?,?)", account_a, comment_a, pid_a)
	return err
}

func ShowAllCommentBypid(pid_a string, db *sql.DB) (commentDB []RemarkDB, err error) {
	sqlStr := "select * from comment where uid = ? order by id desc"

	rows, err := db.Query(sqlStr, pid_a)
	if err != nil {
		return commentDB, err
	}
	defer rows.Close()
	for rows.Next() {
		var c RemarkDB
		err = rows.Scan(&c.Id, &c.Account, &c.Content, &c.Uid)
		if err != nil {
			return commentDB, err
		}
		commentDB = append(commentDB, c)
	}
	return commentDB, nil
}

func CalculateCommentCount(pid_a string, db *sql.DB) (count int, err error) {
	sqlStr := "select count(*) from comment where uid = ?"
	err = db.QueryRow(sqlStr, pid_a).Scan(&count)
	return count, err
}

func QueryCommentDBByAccount(account_a string, db *sql.DB) (commentDB []RemarkDB, err error) {
	sqlStr := "select * from comment where account = ?"
	rows, err := db.Query(sqlStr, account_a)
	if err != nil {
		//log.Println(err)
		return commentDB, err
	}
	defer rows.Close()
	for rows.Next() {
		var c RemarkDB
		err = rows.Scan(&c.Id, &c.Account, &c.Content, &c.Uid)
		if err != nil {
			return commentDB, err
		}
		commentDB = append(commentDB, c)
	}
	return commentDB, nil
}

func DeleteCommentByUid(uid_s string, db *sql.DB) error {
	_, err := db.Exec("delete from comment where uid = ?", uid_s)
	return err
}

//==================================<服务器api>========================

func UseTheCommentApiServer(r *gin.Engine, db *sql.DB) {
	r.POST("/api/comment/add", JWT.AuthMiddleware(), func(c *gin.Context) {
		account := c.PostForm("account")
		comment := c.PostForm("comment")
		Uid := c.PostForm("uid")
		err := AddCommentDBTools(comment, account, Uid, db)
		if err != nil {
			c.JSON(500, gin.H{
				"code":    500,
				"status":  "error",
				"message": "添加用户失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code":    200,
			"status":  "success",
			"message": "添加用户成功",
		})

	})

	r.POST("/api/comment/showbyuid", func(c *gin.Context) {
		pid := c.PostForm("pid")
		commentDB, err := ShowAllCommentBypid(pid, db)
		if err != nil {
			c.JSON(500, gin.H{
				"code":    500,
				"status":  "error",
				"message": "获取用户失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code":    200,
			"status":  "success",
			"message": "获取用户成功",
			"data":    commentDB,
		})

	})

	r.POST("/api/comment/count", func(c *gin.Context) {
		pid := c.PostForm("pid")
		count, err := CalculateCommentCount(pid, db)
		if err != nil {
			c.JSON(500, gin.H{
				"code":    500,
				"status":  "error",
				"message": "获取用户失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code":    200,
			"status":  "success",
			"message": "获取用户成功",
			"data":    count,
		})
	})

	r.POST("/api/comment/querybyaccount", func(c *gin.Context) {
		account := c.PostForm("account")
		//log.Println(account)
		commentDB, err := QueryCommentDBByAccount(account, db)
		//log.Println(commentDB)
		if err != nil {
			c.JSON(500, gin.H{
				"code":    500,
				"status":  "error",
				"message": "获取用户失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code":    200,
			"status":  "success",
			"message": "获取用户成功",
			"data":    commentDB,
		})
	})
}
