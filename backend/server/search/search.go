package search

import (
	"database/sql"
	"github.com/gin-gonic/gin"
)

// ===========================<数据库操作 Tools>=================
func QueryDBBySearchString(s string, db *sql.DB) (r []FindProjectDB, err error) {

	// 1. 基础 SQL
	sqlStr := `
	SELECT id, title, description, type, account, date, pid, praise, remark
	FROM remarkproject
	WHERE 1=0
	`

	// 2. 拆分关键词
	words := ChunkString(s, 2) // 固定2字符切分（更稳定）

	// 3. 动态拼接 OR 条件
	var args []any

	for range words {
		sqlStr += `
		OR title LIKE ?
		OR description LIKE ?
		OR type LIKE ?
		`
	}

	// 4. 参数填充
	for _, v := range words {
		like := "%" + v + "%"
		args = append(args, like, like, like)
	}

	// 5. 执行一次查询
	rows, err := db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 6. 去重容器
	seen := make(map[int]bool)

	for rows.Next() {
		var pro FindProjectDB

		err = rows.Scan(
			&pro.Id,
			&pro.Title,
			&pro.Description,
			&pro.Type,
			&pro.Account,
			&pro.Date,
			&pro.Pid,
			&pro.Praise,
			&pro.Remark,
		)
		if err != nil {
			return nil, err
		}

		// 7. 去重（关键优化）
		if !seen[pro.Id] {
			seen[pro.Id] = true
			r = append(r, pro)
		}
	}

	return r, nil
}

// -----------------------tools-------------------------
func ChunkString(s string, size int) []string {
	runes := []rune(s)

	var res []string
	for i := 0; i < len(runes); i += size {
		end := i + size
		if end > len(runes) {
			end = len(runes)
		}
		res = append(res, string(runes[i:end]))
	}
	return res
}

// ==========================< 汇总 >=================
func UseSearchApiServer(r *gin.Engine, db *sql.DB) {
	r.GET("/api/search", func(c *gin.Context) {
		searchString := c.Query("search")
		result, err := QueryDBBySearchString(searchString, db)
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
			"data":    result,
		})
		return
	})
}
