package init

import (
	"context"

	"github.com/go-redis/redis/v8"
	"zuoye2.24/srv/basic/config"

	"fmt"
)

var Ctx = context.Background()
var Rdb *redis.Client

func RedisInit() {
	RedisConfig := config.Gen.Redis
	Addr := fmt.Sprintf("%s:%d",
		RedisConfig.Host,
		RedisConfig.Port,
	)
	Rdb = redis.NewClient(&redis.Options{
		Addr:     Addr,
		Password: RedisConfig.Password, // no password set
		DB:       RedisConfig.Database, // use default DB
	})
	fmt.Println("redis连接成功")
}
