package project

import (
	"RemarkLive/backend/server/JWT"
	comment "RemarkLive/backend/server/remark"
	"database/sql"
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type ProjectDB struct {
	Id          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Account     string `json:"account"`
	Date        string `json:"date"`
	Pid         string `json:"pid"`
	Praise      int    `json:"praise"`
	Remark      int    `json:"remark"`
}

// ===========================<数据库操作 Tools>=================
func QueryProjectByType(type_a string, db *sql.DB) (projectDB []ProjectDB, err error) {
	sqlStr := "select * from remarkproject where type = ? order by id desc"

	rows, err := db.Query(sqlStr, type_a)
	if err != nil {
		return projectDB, err
	}
	defer rows.Close()
	for rows.Next() {
		var pro ProjectDB
		err = rows.Scan(&pro.Id, &pro.Title, &pro.Description, &pro.Type, &pro.Account, &pro.Date, &pro.Pid, &pro.Praise, &pro.Remark)
		if err != nil {
			return projectDB, err
		}
		projectDB = append(projectDB, pro)
	}
	return projectDB, nil
}

func AddProjectDBTools(title_a string, description_a string, type_a string, account_a string, date_a string, pid_a string, db *sql.DB) error {
	sqlStr := "insert into remarkproject(title, description, type, account, date, pid, praise, remark) values(?,?,?,?,?,?,?,?)"
	_, err := db.Exec(sqlStr, title_a, description_a, type_a, account_a, date_a, pid_a, 0, 0)
	if err != nil {
		return err
	}
	return nil
}

func queryOneMessageByUid(uid string, db *sql.DB) (messageDB ProjectDB, err error) {
	err = db.QueryRow("select * from remarkproject where pid = ?",
		uid).Scan(&messageDB.Id, &messageDB.Title, &messageDB.Description, &messageDB.Type, &messageDB.Account, &messageDB.Date, &messageDB.Pid, &messageDB.Praise, &messageDB.Remark)
	return messageDB, err
}

func QueryProjectsByAccount(account_a string, db *sql.DB) (projectDB []ProjectDB, err error) {
	sqlStr := "select * from remarkproject where account = ? order by id desc"

	rows, err := db.Query(sqlStr, account_a)
	if err != nil {
		return projectDB, err
	}
	defer rows.Close()
	for rows.Next() {
		var pro ProjectDB
		err = rows.Scan(&pro.Id, &pro.Title, &pro.Description, &pro.Type, &pro.Account, &pro.Date, &pro.Pid, &pro.Praise, &pro.Remark)
		if err != nil {
			return projectDB, err
		}
		projectDB = append(projectDB, pro)
	}
	return projectDB, nil
}

func AlterProjectSubstanceByPid(pid string, description string, type_a string, db *sql.DB) error {
	sqlStr := "update remarkproject set description = ?, type = ?, date = ? where pid = ?"
	date := time.Now().Format("2006-01-02")
	_, err := db.Exec(sqlStr, description, type_a, date, pid)
	return err
}

func DeleteProjectByPid(pid string, db *sql.DB) error {
	sqlStr := "delete from remarkproject where pid = ?"
	_, err := db.Exec(sqlStr, pid)
	return err
}

func QueryProjectNameByUid(pid_S string, db *sql.DB) (string, error) {
	var name string
	err := db.QueryRow("select title from remarkproject where pid = ?", pid_S).Scan(&name)
	if err != nil {
		if err == sql.ErrNoRows {
			return "项目已删除", nil
		}
		return "", err
	}
	return name, nil
}

// ------------------点赞操作------------
func ThumbsUpUpsidePraise(Uis string, db *sql.DB) error {
	sqlStr := "update remarkproject set praise = praise + 1 where pid = ?"
	_, err := db.Exec(sqlStr, Uis)
	return err
}
func SubtractPraise(Uis string, db *sql.DB) error {
	sqlStr := "update remarkproject set praise = praise - 1 where pid = ?"
	_, err := db.Exec(sqlStr, Uis)
	return err
}

// =========================·<图片操作>·=======================================
func saveProjectImage(c *gin.Context, fieldName string, pid string) (string, error) {
	file, err := c.FormFile(fieldName)
	if err != nil {
		return "", nil // 没有图片不是错误
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExts := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
		".webp": true,
	}
	if !allowedExts[ext] {
		return "", fmt.Errorf("不支持的文件类型: %s", ext)
	}

	const maxSize = 5 * 1024 * 1024
	if file.Size > maxSize {
		return "", fmt.Errorf("文件大小超过限制（最大 5MB）")
	}

	// 使用 pid 作为文件名
	fileName := pid + ext

	// 图片存储目录改为 backend/images
	imageDir := "./backend/images/project"
	if err := os.MkdirAll(imageDir, os.ModePerm); err != nil {
		return "", fmt.Errorf("创建目录失败: %v", err)
	}

	savePath := filepath.Join(imageDir, fileName)
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		return "", fmt.Errorf("保存文件失败: %v", err)
	}

	log.Printf("项目图片保存成功: %s", savePath)
	return savePath, nil
}

func DeleteProjectImage(pid string) error {
	imageDir := "./backend/images/project"
	fileName := pid + ".jpg"
	filePath := filepath.Join(imageDir, fileName)

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil // 图片不存在，不需要删除
	}

	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("删除图片失败: %v", err)
	}

	log.Printf("项目图片删除成功: %s", filePath)
	return nil
}

//==================================<服务器api>========================

func UseTheProjectsApiServerse(r *gin.Engine, db *sql.DB) {
	r.POST("/api/projects/show", func(c *gin.Context) {
		webType := c.PostForm("type")
		projectDB, err := QueryProjectByType(webType, db)
		if err != nil {
			c.JSON(200, gin.H{
				"code": 500,
				"msg":  "查询失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code": 200,
			"msg":  "查询成功",
			"data": projectDB,
		})
	})

	r.POST("/api/projects/showOne", func(c *gin.Context) {
		uid := c.PostForm("pid")
		//log.Println("接收到前端Uid请求：", uid)
		projectDB, err := queryOneMessageByUid(uid, db)
		if err != nil {
			log.Println("查询失败：", err)
			c.JSON(200, gin.H{
				"code": 500,
				"msg":  "加载点评失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code": 200,
			"msg":  "加载点评成功",
			"data": projectDB,
		})
	})

	r.POST("/api/projects/add", JWT.AuthMiddleware(), func(c *gin.Context) {
		title := c.PostForm("title")
		description := c.PostForm("description")
		type_a := c.PostForm("type")
		account := c.PostForm("account")
		date := c.PostForm("date")
		pid := c.PostForm("pid")

		// 处理图片上传（如果有），传入 pid 作为文件名
		imagePath, err := saveProjectImage(c, "image", pid)
		if err != nil {
			c.JSON(200, gin.H{
				"code": 400,
				"msg":  "图片上传失败: " + err.Error(),
			})
			return
		}

		// 添加项目到数据库
		err = AddProjectDBTools(title, description, type_a, account, date, pid, db)
		if err != nil {
			log.Printf("添加项目失败: %v", err)
			c.JSON(200, gin.H{
				"code": 500,
				"msg":  "添加失败",
			})
			return
		}

		responseData := gin.H{
			"code": 200,
			"msg":  "添加成功",
		}

		if imagePath != "" {
			responseData["imagePath"] = imagePath
		}

		c.JSON(200, responseData)
	})

	r.POST("/api/projects/praise/add", JWT.AuthMiddleware(), func(c *gin.Context) {
		//点赞
		uid := c.PostForm("pid")
		err := ThumbsUpUpsidePraise(uid, db)
		if err != nil {
			c.JSON(200, gin.H{
				"code": 500,
				"msg":  "点赞失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code": 200,
			"msg":  "点赞成功",
		})
	})
	r.POST("/api/projects/praise/subtract", JWT.AuthMiddleware(), func(c *gin.Context) {
		//取消点赞
		uid := c.PostForm("pid")
		err := SubtractPraise(uid, db)
		if err != nil {
			c.JSON(200, gin.H{
				"code": 500,
				"msg":  "取消点赞失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code": 200,
			"msg":  "取消点赞成功",
		})
	})

	r.POST("/api/projects/queryprivate", func(c *gin.Context) {
		projectDB, err := QueryProjectsByAccount(c.PostForm("account"), db)
		if err != nil {
			c.JSON(200, gin.H{
				"code":    500,
				"message": "查询失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code":    200,
			"message": "查询成功",
			"data":    projectDB,
		})
	})

	r.POST("/api/projects/alter", JWT.AuthMiddleware(), func(c *gin.Context) {
		err := AlterProjectSubstanceByPid(c.PostForm("pid"), c.PostForm("description"), c.PostForm("type"), db)
		if err != nil {
			c.JSON(500, gin.H{
				"code":    500,
				"message": "修改失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code":    200,
			"message": "修改成功",
		})
	})

	r.POST("/api/projects/delete", JWT.AuthMiddleware(), func(c *gin.Context) {
		err := DeleteProjectByPid(c.PostForm("pid"), db)
		err = comment.DeleteCommentByUid(c.PostForm("pid"), db)
		err = DeleteProjectImage(c.PostForm("pid"))
		if err != nil {
			c.JSON(500, gin.H{
				"code":    500,
				"message": "删除失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code":    200,
			"message": "删除成功",
		})
	})

	r.GET("/api/projects/show/title", func(c *gin.Context) {
		//log.Println("查询项目名：", c.Query("pid"))
		name, err := QueryProjectNameByUid(c.Query("pid"), db)
		//log.Println("查询项目名：", name)
		if err != nil {
			c.JSON(500, gin.H{
				"code":    500,
				"message": "查询失败",
			})
			return
		}
		c.JSON(200, gin.H{
			"code":    200,
			"message": "查询成功",
			"data":    name,
		})
	})

}
