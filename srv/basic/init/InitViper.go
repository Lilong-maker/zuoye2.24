package init

import (
	"fmt"

	"github.com/spf13/viper"
	"zuoye2.24/srv/basic/config"
)

func ViperInit() {
	viper.SetConfigFile("C:\\Users\\Lenovo\\Desktop\\zuoye2.24\\config.yml")
	err = viper.ReadInConfig()
	if err != nil {
		return
	}
	err = viper.Unmarshal(&config.Gen)
	if err != nil {
		return
	}
	fmt.Println("配置文件加载成功")
}
