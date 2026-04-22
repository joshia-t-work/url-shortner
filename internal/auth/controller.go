package auth

import "github.com/gin-gonic/gin"

type controller struct {
	model *model
}

func NewController(m *model) *controller {
	return &controller{model: m}
}

func (c *controller) RegisterRoutes(r *gin.Engine, fastLimit gin.HandlerFunc, strictLimit gin.HandlerFunc) {
	r.POST("/login", strictLimit, c.Login)
	r.POST("/register", strictLimit, c.Register)
	// backend
	r.GET("/api/get-user", fastLimit, c.GetUser)
}

func (c *controller) Login(gctx *gin.Context) {
	var req UserCredential

	// UNMARSHAL (Parse the JSON into our struct)
	if err := gctx.ShouldBindJSON(&req); err != nil {
		gctx.JSON(400, gin.H{"error": "Invalid JSON"})
		return
	}

	token, err := c.model.Login(req)
	if err != nil {
		gctx.JSON(err.GetCode(), gin.H{"error": err.GetMessage()})
		return
	}

	gctx.JSON(200, gin.H{"token": token})
}

func (c *controller) Register(gctx *gin.Context) {
	var req UserCredential

	// UNMARSHAL (Parse the JSON into our struct)
	if err := gctx.ShouldBindJSON(&req); err != nil {
		gctx.JSON(400, gin.H{"error": "Invalid JSON"})
		return
	}

	err := c.model.Register(req)
	if err != nil {
		gctx.JSON(err.GetCode(), gin.H{"error": err.GetMessage()})
		return
	}

	gctx.JSON(200, gin.H{"message": "User registered successfully"})
}

func (c *controller) GetUser(gctx *gin.Context) {
	sessionToken := gctx.Query("token")
	if sessionToken == "" {
		gctx.JSON(400, gin.H{"error": "Token is required"})
		return
	}
	userId, err := c.model.GetUserIdBySessionToken(sessionToken)
	if err != nil {
		gctx.JSON(err.GetCode(), gin.H{"error": err.GetMessage()})
		return
	}
	gctx.JSON(200, gin.H{"user_id": userId})
}
