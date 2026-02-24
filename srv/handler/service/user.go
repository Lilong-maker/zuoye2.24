package service

import (
	"context"

	"zuoye2.24/srv/basic/config"
	__ "zuoye2.24/srv/basic/proto"
	"zuoye2.24/srv/handler/model"
)

// server is used to implement helloworld.GreeterServer.
type Server struct {
	__.UnimplementedUserServer
}

// SayHello implements helloworld.GreeterServer
func (s *Server) Login(_ context.Context, in *__.LoginReq) (*__.LoginResp, error) {
	var user model.User
	err := user.FindUser(config.DB, in.Name)
	if err != nil {
		return &__.LoginResp{
			Code: 400,
			Msg:  "参数错误",
		}, nil
	}
	if user.Password != in.Password {
		return &__.LoginResp{
			Code: 400,
			Msg:  "密码错误",
		}, nil
	}
	return &__.LoginResp{
		Code: 200,
		Msg:  "登陆成功",
	}, nil
}

// SayHello implements helloworld.GreeterServer
func (s *Server) GoodsAdd(_ context.Context, in *__.GoodsAddReq) (*__.GoodsAddResp, error) {
	var goods model.Goods
	err := goods.FindGoods(config.DB, in.Name)
	if err != nil {
		return &__.GoodsAddResp{
			Code: 200,
			Msg:  "商品不存在",
		}, nil
	}
	good := model.Goods{
		Name:  in.Name,
		Price: float64(in.Price),
		Num:   int(in.Num),
	}
	err = good.GoodsAdd(config.DB)
	if err != nil {
		return &__.GoodsAddResp{
			Code: 400,
			Msg:  "商品添加失败",
		}, nil
	}
	return &__.GoodsAddResp{
		Code: 200,
		Msg:  "商品添加成功",
	}, nil
}

// SayHello implements helloworld.GreeterServer
func (s *Server) GoodsDelete(_ context.Context, in *__.GoodsDeleteReq) (*__.GoodsDeleteResp, error) {
	var goods model.Goods
	err := goods.FindGoodsDelete(config.DB, in.Id)
	if err != nil {
		return &__.GoodsDeleteResp{
			Code: 400,
			Msg:  "商品不存在",
		}, nil
	}
	err = goods.GoodsDelete(config.DB, in.Id)
	if err != nil {
		return &__.GoodsDeleteResp{
			Code: 400,
			Msg:  "商品删除失败",
		}, nil
	}
	return &__.GoodsDeleteResp{
		Code: 200,
		Msg:  "商品删除成功",
	}, nil
}

// SayHello implements helloworld.GreeterServer
func (s *Server) GoodsUpdate(_ context.Context, in *__.GoodsUpdateReq) (*__.GoodsUpdateResp, error) {
	var goods model.Goods
	err := goods.FindGoodsDelete(config.DB, in.Id)
	if err != nil {
		return &__.GoodsUpdateResp{
			Code: 400,
			Msg:  "商品不存在",
		}, nil
	}
	goods.Name = in.Name
	goods.Price = float64(in.Price)
	goods.Num = int(in.Num)
	err = goods.UpdateGoods(config.DB, in.Id)
	if err != nil {
		return &__.GoodsUpdateResp{
			Code: 200,
			Msg:  "商品修改失败",
		}, nil
	}
	return &__.GoodsUpdateResp{
		Code: 200,
		Msg:  "商品修改成功",
	}, nil
}
