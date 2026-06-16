package Leave

import (
	"RemarkLive/backend/server/JWT"
	"database/sql"
	"github.com/gin-gonic/gin"
	"log"
)

type LeaveMessageDB struct {
	Id        int    `json:"id"`
	Account   string `json:"account"`
	LeaveWord string `json:"leaveword"`
}

// ===========================<数据库操作 Tools>=================

// 更新留言
func UpdateLeaveMessage(account string, leaveword string, db *sql.DB) error {
	// 先查询是否存在
	var count int
	err := db.QueryRow("select count(*) from leaveword where account = ?", account).Scan(&count)
	if err != nil {
		return err
	}

	if count > 0 {
		// 存在则更新
		_, err = db.Exec("update leaveword set leaveword = ? where account = ?", leaveword, account)
		return err
	} else {
		// 不存在则插入
		_, err = db.Exec("insert into leaveword(account, leaveword) values(?, ?)", account, leaveword)
		return err
	}
}

func QueryLeaveMessage(account_s string, db *sql.DB) (string, error) {
	var LeaveWord string
	err := db.QueryRow("select leaveword from leaveword where account = ?", account_s).Scan(&LeaveWord)
	return LeaveWord, err
}

// ==================================<服务器api>========================
func UseLeaveMessageApiServer(r *gin.Engine, db *sql.DB) {
	r.POST("/api/leaveword/update", JWT.AuthMiddleware(), func(c *gin.Context) {
		account := c.PostForm("account")
		leaveword := c.PostForm("leaveword")
		err := UpdateLeaveMessage(account, leaveword, db)
		if err != nil {
			c.JSON(200, gin.H{
				"code":    500,
				"message": "留言失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code": 200,
		})
	})

	r.POST("/api/leaveword/query", func(c *gin.Context) {
		account := c.PostForm("account")
		leaveMessageDB, err := QueryLeaveMessage(account, db)
		if err != nil {
			log.Println(err)
			c.JSON(200, gin.H{
				"code":    500,
				"message": "查询失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code":    200,
			"message": "查询成功",
			"data":    leaveMessageDB,
		})
	})
}
