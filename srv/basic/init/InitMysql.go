package init

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"zuoye2.24/srv/basic/config"
	"zuoye2.24/srv/handler/model"
)

var err error

func MysqlInit() {
	MysqlConfig := config.Gen.Mysql
	// 参考 https://github.com/go-sql-driver/mysql#dsn-data-source-name 获取详情
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		MysqlConfig.User,
		MysqlConfig.Password,
		MysqlConfig.Host,
		MysqlConfig.Port,
		MysqlConfig.Database,
	)
	config.DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	fmt.Println("数据库连接成功")
	err = config.DB.AutoMigrate(&model.User{}, &model.Goods{})
	if err != nil {
		return
	}
	fmt.Println("表迁移成功")
}
