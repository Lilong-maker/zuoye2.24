package request

type Login struct {
	Name     string `form:"name"   binding:"required"`
	Password string `form:"password" binding:"required"`
}
type Goods struct {
	Name  string  `form:"name"   binding:"required"`
	Price float64 `form:"price" binding:"required"`
	Num   int     `form:"num" binding:"required"`
}
type GoodsDelete struct {
	Id int `form:"id" binding:"required"`
}
