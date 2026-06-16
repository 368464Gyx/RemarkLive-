package image

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// 保存图片文件并返回文件路径
func saveProjectImage(c *gin.Context, fieldName string) (string, error) {
	// 1. 获取上传的文件
	file, err := c.FormFile(fieldName)
	if err != nil {
		return "", fmt.Errorf("获取文件失败: %v", err)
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
		return "", fmt.Errorf("不支持的文件类型: %s，仅支持 jpg、png、gif、webp", ext)
	}

	// 3. 验证文件大小（限制为 5MB）
	const maxSize = 5 * 1024 * 1024 // 5MB
	if file.Size > maxSize {
		return "", fmt.Errorf("文件大小超过限制（最大 5MB）")
	}

	// 4. 生成唯一文件名：时间戳_原始文件名
	timestamp := time.Now().Unix()
	fileName := fmt.Sprintf("%d_%s%s", timestamp, strings.TrimSuffix(file.Filename, ext), ext)

	// 5. 确保图片目录存在
	imageDir := "images/project"
	if err := os.MkdirAll(imageDir, os.ModePerm); err != nil {
		return "", fmt.Errorf("创建目录失败: %v", err)
	}

	// 6. 完整保存路径
	savePath := filepath.Join(imageDir, fileName)

	// 7. 保存文件
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		return "", fmt.Errorf("保存文件失败: %v", err)
	}

	log.Printf("项目图片保存成功: %s (大小: %.2f KB)", savePath, float64(file.Size)/1024)
	return savePath, nil
}

// 图片上传 API 路由
func UseImageApiServer(r *gin.Engine) {
	//头像显示
	r.GET("/api/image/header/show", func(c *gin.Context) {
		id := c.Query("imageuid")
		if id == "" {
			c.JSON(400, gin.H{
				"code":    400,
				"message": "缺少 imageuid 参数",
			})
			return
		}

		// 支持的图片后缀
		extensions := []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}

		// 尝试找到存在的图片文件
		var imagePath string
		for _, ext := range extensions {
			path := filepath.Join("backend/images/headerfile", id+ext)
			if _, err := os.Stat(path); err == nil {
				imagePath = path
				break
			}
		}

		if imagePath == "" {
			c.JSON(404, gin.H{
				"code":    404,
				"message": "头像不存在",
			})
			return
		}

		c.File(imagePath)
	})

	// 项目图片上传接口
	r.POST("/api/image/projects/add", func(c *gin.Context) {
		// 保存上传的图片
		imagePath, err := saveProjectImage(c, "image")
		if err != nil {
			log.Printf("图片上传失败: %v", err)
			c.JSON(200, gin.H{
				"code":    400,
				"message": err.Error(),
			})
			return
		}

		// 返回成功响应和图片路径
		c.JSON(200, gin.H{
			"code":    200,
			"message": "图片上传成功",
			"data": gin.H{
				"imagePath": imagePath,
				"imageUrl":  "http://localhost:8080/" + imagePath,
			},
		})
	})

}
