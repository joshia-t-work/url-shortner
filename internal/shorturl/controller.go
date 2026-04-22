package shorturl

import (
	"net/http"
	"url-shortener/messaging"

	"github.com/gin-gonic/gin"
	"github.com/rabbitmq/amqp091-go"
)

type controller struct {
	model   *model
	channel *amqp091.Channel
}

func NewController(m *model, ch *amqp091.Channel) *controller {
	return &controller{model: m, channel: ch}
}

func (c *controller) RegisterRoutes(r *gin.Engine, fastLimit gin.HandlerFunc, strictLimit gin.HandlerFunc) {
	r.POST("/shorten", strictLimit, c.Shorten)
	r.POST("/remove", strictLimit, c.Remove)
	r.GET("/stats/:code", fastLimit, c.Stats)
	r.GET("/:code", fastLimit, c.Redirect)
}

func (c *controller) Redirect(gctx *gin.Context) {
	// Parse
	code := gctx.Param("code")
	ctx := gctx.Request.Context()

	url, err := c.model.ResolveShortCode(ctx, code)
	if err != nil {
		gctx.JSON(err.GetCode(), gin.H{"error": err.GetMessage()})
		return
	}

	go messaging.PublishClick(c.channel, code, gctx.ClientIP())
	gctx.Redirect(http.StatusMovedPermanently, url)
}

func (c *controller) Shorten(gctx *gin.Context) {
	var req struct {
		URL   string `json:"url"`
		Token string `json:"token"`
	}

	// UNMARSHAL (Parse the JSON into our struct)
	if err := gctx.ShouldBindJSON(&req); err != nil {
		gctx.JSON(400, gin.H{"error": "Invalid JSON"})
		return
	}

	shortCode, err := c.model.Shorten(gctx.Request.Context(), req.URL)
	if err != nil {
		gctx.JSON(err.GetCode(), gin.H{"error": err.GetMessage()})
		return
	}

	// Return the result as JSON
	if req.Token != "" {
		go messaging.PublishTakeOwnership(c.channel, shortCode, req.Token)
	}
	gctx.JSON(200, gin.H{"short_code": shortCode})
}

func (c *controller) Remove(gctx *gin.Context) {
	var req struct {
		code  string
		Token string
	}

	// UNMARSHAL (Parse the JSON into our struct)
	if err := gctx.ShouldBindJSON(&req); err != nil {
		gctx.JSON(400, gin.H{"error": "Invalid JSON"})
		return
	}

	err := c.model.Remove(gctx.Request.Context(), req.code, req.Token)
	if err != nil {
		gctx.JSON(err.GetCode(), gin.H{"error": err.GetMessage()})
		return
	}

	gctx.JSON(200, gin.H{"short_code": req.code})
}

func (c *controller) Stats(gctx *gin.Context) {
	// Parse
	code := gctx.Param("code")
	ctx := gctx.Request.Context()

	clicks, err := c.model.GetClickCount(ctx, code)
	if err != nil {
		gctx.JSON(err.GetCode(), gin.H{"error": err.GetMessage()})
		return
	}

	uniqueVisitors, err := c.model.GetUniqueVisitors(ctx, code)
	if err != nil {
		gctx.JSON(err.GetCode(), gin.H{"error": err.GetMessage()})
		return
	}

	gctx.JSON(200, gin.H{"clicks": clicks, "unique_visitors": uniqueVisitors})
}
