package invoker

import "github.com/ego-component/egorm"

var DB *egorm.Component

func Init() error {
	// 资源初始化
	// DB
	DB = egorm.Load("").Build()
	// other resources

	return nil
}
