package router

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"zuoye2.24/bff/handler/service"
)

func Router() *gin.Engine {
	r := gin.Default()
	r.GET("/", func(c *gin.Context) {
		time.Sleep(5 * time.Second)
		c.String(http.StatusOK, "Welcome Gin Server")
	})
	r.POST("Login", service.Login)
	r.POST("GoodsAdd", service.GoodsAdd)
	r.DELETE("GoodsDelete", service.GoodsDelete)
	return r
}
