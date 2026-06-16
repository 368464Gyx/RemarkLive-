package Tools

import (
	"database/sql"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"log"
	"os"
	"path/filepath"
)

type CommentDB struct {
	Id      int    `json:"id"`
	Account string `json:"account"`
	Content string `json:"content"`
	Uid     string `json:"uid"`
}

type PraiseDB struct {
	Id  int    `json:"id"`
	Uid string `json:"uid"`
}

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

// *****************************< 数据库操作工具 >***********************************

// ====>TO PROJECT
func QueryComentInUidCount(Uid string, db *sql.DB) (count int, err error) {
	//-----查询评论数量-------
	sqlStr := "select count(*) from comment where uid = ?"
	err = db.QueryRow(sqlStr, Uid).Scan(&count)
	return count, err
}

func QueryUpvoteInUidCount(Uid string, db *sql.DB) (count int, err error) {
	//-----查询点赞数量-------
	err = db.QueryRow("select count(*) from praise where pid = ?", Uid).Scan(&count)
	return count, err
}

// ======>TO USER
func QueryCommentByAccountCount(Account string, db *sql.DB) (count int, err error) {
	//查询账户评论数量
	sqlStr := "select count(*) from comment where account = ?"
	err = db.QueryRow(sqlStr, Account).Scan(&count)
	return count, err
}
func QueryUpvoteByAccountCount(Account string, db *sql.DB) (count int, err error) {
	//查询账户点赞数量
	sqlStr := "select count(*) from praise where account = ?"
	err = db.QueryRow(sqlStr, Account).Scan(&count)
	return count, err
}

func QueryBECommentCountByAccount(Account string, db *sql.DB) (int, error) {
	// 查询用户被评论总数
	sqlStr := `
		SELECT COUNT(*) 
		FROM comment c
		INNER JOIN remarkproject rp ON c.uid = rp.pid
		WHERE rp.account = ?
	`
	var count int
	err := db.QueryRow(sqlStr, Account).Scan(&count)
	return count, err
}
func QueryBEUpvotedCountByAccount(Account string, db *sql.DB) (int, error) {
	// 查询账户被赞总数
	sqlStr := `
		SELECT COUNT(*) 
		FROM praise p
		INNER JOIN remarkproject rp ON p.pid = rp.pid
		WHERE rp.account = ?
	`

	var count int
	err := db.QueryRow(sqlStr, Account).Scan(&count)
	return count, err
}

// 查询所有项目并按热度排序（点赞数*0.4 + 评论数*0.6）
func QueryProjectsOrderByHotness(db *sql.DB) ([]ProjectDB, error) {
	sqlStr := `
		SELECT p.id, p.title, p.description, p.type, p.account, p.date, p.pid, p.praise, p.remark
		FROM remarkproject p
		LEFT JOIN (
			SELECT pid, COUNT(*) as praise_count 
			FROM praise 
			GROUP BY pid
		) pr ON p.pid = pr.pid
		LEFT JOIN (
			SELECT uid, COUNT(*) as comment_count 
			FROM comment 
			GROUP BY uid
		) c ON p.pid = c.uid
		ORDER BY (COALESCE(pr.praise_count, 0) * 0.4 + COALESCE(c.comment_count, 0) * 0.6) DESC
	`

	rows, err := db.Query(sqlStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []ProjectDB
	for rows.Next() {
		var p ProjectDB
		err = rows.Scan(&p.Id, &p.Title, &p.Description, &p.Type, &p.Account, &p.Date, &p.Pid, &p.Praise, &p.Remark)
		if err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}

	return projects, nil
}

// 按类型查询项目并按热度排序
func QueryProjectsByTypeOrderByHotness(type_a string, db *sql.DB) ([]ProjectDB, error) {
	sqlStr := `
		SELECT p.id, p.title, p.description, p.type, p.account, p.date, p.pid, p.praise, p.remark
		FROM remarkproject p
		LEFT JOIN (
			SELECT pid, COUNT(*) as praise_count 
			FROM praise 
			GROUP BY pid
		) pr ON p.pid = pr.pid
		LEFT JOIN (
			SELECT uid, COUNT(*) as comment_count 
			FROM comment 
			GROUP BY uid
		) c ON p.pid = c.uid
		WHERE p.type = ?
		ORDER BY (COALESCE(pr.praise_count, 0) * 0.4 + COALESCE(c.comment_count, 0) * 0.6) DESC
	`

	rows, err := db.Query(sqlStr, type_a)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []ProjectDB
	for rows.Next() {
		var p ProjectDB
		err = rows.Scan(&p.Id, &p.Title, &p.Description, &p.Type, &p.Account, &p.Date, &p.Pid, &p.Praise, &p.Remark)
		if err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}

	return projects, nil
}

func QueryTheMaxHotProjectByType(type_a string, db *sql.DB) (ProjectDB, error) {
	//查找各类别最高热度项目
	sqlStr := `
		SELECT p.id, p.title, p.description, p.type, p.account, p.date, p.pid, p.praise, p.remark
		FROM remarkproject p
		LEFT JOIN (
			SELECT pid, COUNT(*) as praise_count 
			FROM praise 
			GROUP BY pid
		) pr ON p.pid = pr.pid
		LEFT JOIN (
			SELECT uid, COUNT(*) as comment_count 
			FROM comment 
			GROUP BY uid
		) c ON p.pid = c.uid
		WHERE p.type = ?
		ORDER BY (COALESCE(pr.praise_count, 0) * 0.4 + COALESCE(c.comment_count, 0) * 0.6) DESC
		LIMIT 1
	`

	var project ProjectDB
	err := db.QueryRow(sqlStr, type_a).Scan(
		&project.Id,
		&project.Title,
		&project.Description,
		&project.Type,
		&project.Account,
		&project.Date,
		&project.Pid,
		&project.Praise,
		&project.Remark,
	)

	return project, err
}

// --------------------------调用组合工具api ------------------------------
func UseGroupToolsAPIServer(r *gin.Engine, db *sql.DB) {
	r.POST("/api/tools/hotlist/all", func(c *gin.Context) {
		projectDB, err := QueryProjectsOrderByHotness(db)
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
			"data":    projectDB,
		})
	})
	r.POST("/api/tools/hotlist/type", func(c *gin.Context) {
		type_a := c.PostForm("type")
		projectDB, err := QueryProjectsByTypeOrderByHotness(type_a, db)
		if err != nil {
			c.JSON(500, gin.H{
				"code":    500,
				"message": "查询失败",
			})
		}
		c.JSON(200, gin.H{
			"code":    200,
			"message": "查询成功",
			"data":    projectDB,
		})
	})

	r.GET("/api/tools/image/find", func(c *gin.Context) {
		imageName := c.Query("imageName")
		if imageName == "" {
			c.JSON(400, gin.H{"error": "imageName is required"})
			return
		}

		imageName = filepath.Base(imageName)

		wd, _ := os.Getwd()

		// ✅ 加上 backend
		basePath := filepath.Join(wd, "backend", "images", "project")

		exts := []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}

		for _, ext := range exts {
			fullPath := filepath.Join(basePath, imageName+ext)
			log.Println("checking:", fullPath)

			if _, err := os.Stat(fullPath); err == nil {
				c.File(fullPath)
				return
			}
		}

		// 默认图
		defaultImage := filepath.Join(wd, "backend", "images", "default.png")
		if _, err := os.Stat(defaultImage); err == nil {
			c.File(defaultImage)
			return
		}

		c.JSON(404, gin.H{"error": "file not found"})
	})

	//------------------------>QUERY COUNT TOOLS<-------------------------------
	r.GET("/api/tools/query/count/comment", func(c *gin.Context) {
		// 查询账户评论数量
		account := c.Query("account")
		count, err := QueryCommentByAccountCount(account, db)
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
			"data":    count,
		})
	})
	r.GET("/api/tools/query/count/upvote", func(c *gin.Context) {
		// 获取账户被赞数量
		account := c.Query("account")
		count, err := QueryUpvoteByAccountCount(account, db)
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
			"data":    count,
		})
	})
	r.GET("/api/tools/query/count/commented", func(c *gin.Context) {
		// 获取账户被赞数量
		uid := c.Query("uid")
		count, err := QueryBECommentCountByAccount(uid, db)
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
			"data":    count,
		})
	})
	r.GET("/api/tools/query/count/upvoted", func(c *gin.Context) {
		// 获取账户被赞数量
		uid := c.Query("uid")
		count, err := QueryBEUpvotedCountByAccount(uid, db)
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
			"data":    count,
		})
	})

	r.POST("/api/tools/query/project/maxtype", func(c *gin.Context) {
		type_a := c.PostForm("type")
		log.Println("查询项目：", type_a)
		projectDB, err := QueryTheMaxHotProjectByType(type_a, db)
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
			"data":    projectDB,
		})
		return
	})

}
