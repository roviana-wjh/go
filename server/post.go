package server

import (
	"awesomeProject1/model"
	"awesomeProject1/utils"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SearchArticle(c *gin.Context) {
	fmt.Println("SearchArticle")
	q := c.Query("q")
	fmt.Println("search q =", q)
	if q == "" {
		c.JSON(200, gin.H{
			"list": []interface{}{},
		})
		return
	}

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  q,
				"fields": []string{"title", "content"},
			},
		},
	}

	body, _ := json.Marshal(query)

	res, err := utils.ES.Search(
		utils.ES.Search.WithIndex("articles"),
		utils.ES.Search.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		c.JSON(500, gin.H{"msg": err.Error()})
		return
	}
	defer res.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		c.JSON(500, gin.H{"msg": err.Error()})
		return
	}
	b, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println("ES raw result:\n", string(b))

	hitsWrapper := result["hits"].(map[string]interface{})
	hits := hitsWrapper["hits"].([]interface{})

	list := make([]interface{}, 0)
	for _, hit := range hits {
		src := hit.(map[string]interface{})["_source"]
		list = append(list, src)
	}

	c.JSON(200, gin.H{
		"list": list,
	})
}

func PublishArticle(c *gin.Context) {
	userID := c.MustGet("userId").(uint)

	var req struct {
		ID uint `json:"id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"msg": err.Error()})
		return
	}

	model.DB.Model(&model.Article{}).
		Where("id = ? AND author_id = ?", req.ID, userID).
		Updates(map[string]interface{}{
			"status": "published",
		})

	c.JSON(200, gin.H{"msg": "发布成功"})
}

func SavePost(c *gin.Context) {
	userId, exists := c.Get("userId")
	if !exists {
		c.JSON(401, gin.H{
			"msg": "未登录",
		})
		return
	}
	var req struct {
		Content string `json:"content" `
		Image   string `json:"image" `
		Title   string `json:"title" `
		ID      uint   `json:"id"`
	}
	if err := c.ShouldBind(&req); err != nil {
		log.Println("bind error:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.ID == 0 {
		article := model.Article{
			Title:    req.Title,
			Content:  req.Content,
			Image:    req.Image,
			AuthorID: userId.(uint),
			Status:   "draft",
		}
		model.DB.Create(&article)
		SynArticleTOES(article)
		c.JSON(http.StatusOK, gin.H{
			"msg": "草稿已保存",
			"id":  article.ID,
		})
		return
	}
	model.DB.Model(&model.Article{}).
		Where("id = ? AND author_id = ?", req.ID, userId).
		Updates(map[string]interface{}{
			"title":   req.Title,
			"content": req.Content,
			"image":   req.Image,
		})
	c.JSON(http.StatusOK, gin.H{
		"msg": "草稿更新成功",
	})
}
func DraftPost(c *gin.Context) {
	userId, exists := c.Get("userId")
	if !exists {
		c.JSON(401, gin.H{
			"msg": "未登录",
		})
	}
	var drafts []model.Article
	model.DB.Where("author_id = ? AND status='draft'", userId).Order("created_at desc").Find(&drafts)
	c.JSON(200, gin.H{
		"list": drafts,
	})
}
func GetPost(c *gin.Context) {
	id := c.Query("id")
	var article model.Article
	if err := model.DB.First(&article, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "文章不存在",
		})
		return
	}
	model.DB.Model(&article).Update("view_count", gorm.Expr("view_count + ?", 1))
	c.JSON(http.StatusOK, gin.H{
		"article": article,
	})
}
func SynArticleTOES(article model.Article) {
	doc := map[string]interface{}{
		"id":         article.ID,
		"title":      article.Title,
		"content":    article.Content,
		"author_id":  article.AuthorID,
		"created_at": article.CreatedAt,
	}
	data, _ := json.Marshal(doc)
	utils.ES.Index(
		"articles",
		bytes.NewReader(data),
	)
}
