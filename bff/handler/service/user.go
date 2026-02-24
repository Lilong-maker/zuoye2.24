package service

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"zuoye2.24/bff/basic/config"
	"zuoye2.24/bff/handler/request"
	__ "zuoye2.24/srv/basic/proto"
)

func Login(c *gin.Context) {
	var form request.Login
	// 根据 Content-Type Header 推断使用哪个绑定器。
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数错误",
		})
		return
	}
	r, err := config.UserClient.Login(c, &__.LoginReq{
		Name:     form.Name,
		Password: form.Password,
	})
	if err != nil {
		log.Fatalf("could not greet: %v", err)
	}
	c.JSON(http.StatusBadRequest, gin.H{
		"code": r.Code,
		"msg":  r.Msg,
	})
}
func GoodsAdd(c *gin.Context) {
	var form request.Goods
	// 根据 Content-Type Header 推断使用哪个绑定器。
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数错误",
		})
		return
	}
	r, err := config.UserClient.GoodsAdd(c, &__.GoodsAddReq{
		Name:  form.Name,
		Price: uint32(form.Price),
		Num:   int64(form.Num),
	})
	if err != nil {
		log.Fatalf("could not greet: %v", err)
	}
	c.JSON(http.StatusBadRequest, gin.H{
		"code": r.Code,
		"msg":  r.Msg,
	})
}
func GoodsDelete(c *gin.Context) {
	var form request.GoodsDelete
	// 根据 Content-Type Header 推断使用哪个绑定器。
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数错误",
		})
		return
	}
	r, err := config.UserClient.GoodsDelete(c, &__.GoodsDeleteReq{
		Id: int64(form.Id),
	})
	if err != nil {
		log.Fatalf("could not greet: %v", err)
	}
	c.JSON(http.StatusBadRequest, gin.H{
		"code": r.Code,
		"msg":  r.Msg,
	})
}
