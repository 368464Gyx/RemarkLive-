package user

import (
	"RemarkLive/backend/server/JWT"
	"database/sql"
	"fmt"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type UserDB struct {
	Id       int    `json:"id"`
	Account  string `json:"account"`
	Password string `json:"password"`
	Nick     string `json:"nick"`
}

// ===========================<数据库操作 Tools>=================
func QueryOneUser(account string, db *sql.DB) (userDB UserDB, err error) {
	sqlStr := "select id, nick, account, password from user where account = ?"
	err = db.QueryRow(sqlStr, account).Scan(&userDB.Id, &userDB.Nick, &userDB.Account, &userDB.Password)
	return userDB, err
}

func AddTheUserDBTools(nick_a string, account_a string, password_a string, db *sql.DB) error {
	ret, err := db.Exec("insert into user(nick,account,password) values(?,?,?)",
		nick_a, account_a, password_a)
	if err != nil {
		fmt.Println("Exec failed, err:", err)
		return err
	}
	Uid, err := ret.LastInsertId()
	if err != nil {
		fmt.Println("GetLastInsertId failed, err:", err)
		return err
	}
	fmt.Println("Insert success, id:", Uid)
	return nil
}

func UpdateTheNickDBTool(account_a string, nick_a string, db *sql.DB) error {
	//log.Println("修改昵称：", account_a, nick_a)
	ret, err := db.Exec("update user set nick = ? where account = ?",
		nick_a, account_a)
	if err != nil {
		fmt.Println("Exec failed, err:", err)
		return err
	}
	Uid, err := ret.LastInsertId()
	if err != nil {
		fmt.Println("GetLastInsertId failed, err:", err)
		return err
	}
	fmt.Println("Update success, id:", Uid)
	return nil
}

func UpdateHeaderFileImage(account string, c *gin.Context) error {
	// 1. 获取上传的文件
	file, err := c.FormFile("headerimage")
	if err != nil {
		log.Printf("获取头像文件失败: %v", err)
		return fmt.Errorf("获取文件失败: %v", err)
	}

	// 2. 验证文件类型（只允许图片）
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExts := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
		".webp": true,
	}
	if !allowedExts[ext] {
		return fmt.Errorf("不支持的文件类型: %s，仅支持 jpg、png、gif、webp", ext)
	}

	// 3. 验证文件大小（限制为 5MB）
	const maxSize = 5 * 1024 * 1024 // 5MB
	if file.Size > maxSize {
		return fmt.Errorf("文件大小超过限制（最大 5MB）")
	}

	// 4. 确保头像目录存在
	headerDir := "./backend/images/headerfile"
	if err := os.MkdirAll(headerDir, os.ModePerm); err != nil {
		log.Printf("创建头像目录失败: %v", err)
		return fmt.Errorf("创建目录失败: %v", err)
	}

	// 5. 生成文件名：使用 account 作为文件名
	fileName := account + ext
	savePath := filepath.Join(headerDir, fileName)

	// 6. 检查是否存在同名文件
	if _, err := os.Stat(savePath); err == nil {
		log.Printf("发现同名头像文件，将覆盖: %s", savePath)
		// 删除旧文件
		if err := os.Remove(savePath); err != nil {
			log.Printf("删除旧头像文件失败: %v", err)
			return fmt.Errorf("删除旧文件失败: %v", err)
		}
	} else {
		log.Printf("新头像文件: %s", savePath)
	}

	// 7. 保存文件
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		log.Printf("保存头像文件失败: %v", err)
		return fmt.Errorf("保存文件失败: %v", err)
	}

	log.Printf("头像保存成功: %s (大小: %.2f KB)", savePath, float64(file.Size)/1024)
	return nil
}

//==================================<服务器api>========================

func UseTheUserApiServer(r *gin.Engine, db *sql.DB) {
	r.POST("/api/user/add", func(c *gin.Context) {
		nick := c.PostForm("nick")
		account := c.PostForm("account")
		password := c.PostForm("password")
		err := AddTheUserDBTools(nick, account, password, db)
		if err != nil {
			c.JSON(200, gin.H{
				"status":  "error",
				"message": "添加用户失败",
			})
			return
		}

		c.JSON(200, gin.H{
			"status":  "success",
			"message": "添加用户成功",
		})

	})
	r.POST("/api/user/login", func(c *gin.Context) {
		account := c.PostForm("account")
		password := c.PostForm("password")
		userR, err := QueryOneUser(account, db)
		log.Println("传回登录请求：", userR)
		if err != nil {
			c.JSON(200, gin.H{
				"status":  "error",
				"message": "用户不存在",
			})
			return
		}
		if userR.Password != password {
			c.JSON(200, gin.H{
				"status":  "error",
				"message": "密码错误",
			})
			return
		}
		tokenString, err := JWT.GenerateJsonWebToken(account)
		if err != nil {
			c.JSON(200, gin.H{
				"code":    500,
				"status":  "error",
				"message": "生成token失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"status":  "success",
			"message": "登录成功",
			"data": gin.H{
				"id":       userR.Id,
				"nick":     userR.Nick,
				"account":  userR.Account,
				"password": userR.Password,
				"token":    tokenString,
			},
		})
	})
	r.POST("/api/user/getnickbyaccount", func(c *gin.Context) {
		account := c.PostForm("account")
		userR, err := QueryOneUser(account, db)
		if err != nil {
			c.JSON(200, gin.H{
				"code":    404,
				"status":  "error",
				"message": "用户不存在",
			})
			return
		}
		c.JSON(200, gin.H{
			"code":    200,
			"status":  "success",
			"message": "查询成功",
			"data": gin.H{
				"nick": userR.Nick,
			},
		})
	})

	r.POST("/api/user/upnick", JWT.AuthMiddleware(), func(c *gin.Context) {
		account := c.PostForm("account")
		nick := c.PostForm("newnick")
		err := UpdateTheNickDBTool(account, nick, db)
		if err != nil {
			c.JSON(200, gin.H{
				"code":    404,
				"status":  "error",
				"message": "用户不存在",
			})
			return
		}
		c.JSON(200, gin.H{
			"code":    200,
			"status":  "success",
			"message": "修改昵称成功",
		})

	})

	r.POST("/api/user/upheaderfile", JWT.AuthMiddleware(), func(c *gin.Context) {
		account := c.PostForm("account")
		err := UpdateHeaderFileImage(account, c)
		if err != nil {
			c.JSON(200, gin.H{
				"code":    404,
				"status":  "error",
				"message": "用户不存在",
			})
			return
		}
		c.JSON(200, gin.H{
			"code":    200,
			"status":  "success",
			"message": "修改头像成功",
		})

	})
}
