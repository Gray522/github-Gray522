package main

import (
	"html/template"
	"xiaomishop/models"
	"xiaomishop/routers"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func main() {
	// 创建一个默认的路由引擎
	r := gin.Default()
	//自定义模板函数  注意要把这个函数放在加载模板前
	r.SetFuncMap(template.FuncMap{
		"UnixToTime": models.UnixToTime,
		"Str2Html":   models.Str2Html,
		"FormatImg":  models.FormatImg,
		"Sub":        models.Sub,
		"Mul":        models.Mul,
		"Substr":     models.Substr,
		"FormatAttr": models.FormatAttr,
	})
	//加载模板 放在配置路由前面
	r.LoadHTMLGlob("templates/**/**/*")
	//配置静态web目录   第一个参数表示路由, 第二个参数表示映射的目录
	r.Static("/static", "./static")

	// 创建基于 cookie 的存储引擎，secret11111 参数是用于加密的密钥
	store := cookie.NewStore([]byte("secret111"))
	//配置session的中间件 store是前面创建的存储引擎，我们可以替换成其他存储引擎
	r.Use(sessions.Sessions("mysession", store))

	// 数据库迁移
	models.DB.AutoMigrate(
		&models.User{},
		&models.Address{},
		&models.Goods{},
		&models.GoodsCate{},
		&models.GoodsAttr{},
		&models.GoodsColor{},
		&models.GoodsImage{},
		&models.GoodsType{},
		&models.GoodsTypeAttribute{},
		&models.Order{},
		&models.OrderItem{},
		&models.Focus{},
		&models.Nav{},
		&models.Setting{},
		&models.Manager{},
		&models.Role{},
		&models.Access{},
		&models.RoleAccess{},
		&models.UserTemp{},
	)

	routers.AdminRoutersInit(r)

	routers.ApiRoutersInit(r)

	routers.DefaultRoutersInit(r)

	r.Run()
}
