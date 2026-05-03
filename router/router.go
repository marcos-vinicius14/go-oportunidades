package router

import "github.com/gin-gonic/gin"

func SetupRouter() {
	r := gin.Default()
	initializeRoutes(r)
	r.Run(":8080")
}
