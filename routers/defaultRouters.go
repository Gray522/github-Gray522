package routers

import (
	"xiaomishop/controllers/xiaomi"
	"xiaomishop/middlewares"

	"github.com/gin-gonic/gin"
)

func DefaultRoutersInit(r *gin.Engine) {
	defaultRouters := r.Group("/")
	{
		defaultRouters.GET("/", xiaomi.DefaultController{}.Index)
		defaultRouters.GET("/category:id", xiaomi.ProductController{}.Category)
		defaultRouters.GET("/detail", xiaomi.ProductController{}.Detail)
		defaultRouters.GET("/product/getImgList", xiaomi.ProductController{}.GetImgList)

		defaultRouters.GET("/cart", xiaomi.CartController{}.Get)
		defaultRouters.GET("/cart/addCart", xiaomi.CartController{}.AddCart)

		defaultRouters.GET("/cart/successTip", xiaomi.CartController{}.AddCartSuccess)
		defaultRouters.GET("/cart/decCart", xiaomi.CartController{}.DecCart)
		defaultRouters.GET("/cart/incCart", xiaomi.CartController{}.IncCart)

		defaultRouters.GET("/cart/changeOneCart", xiaomi.CartController{}.ChangeOneCart)
		defaultRouters.GET("/cart/changeAllCart", xiaomi.CartController{}.ChangeAllCart)
		defaultRouters.GET("/cart/delCart", xiaomi.CartController{}.DelCart)

		defaultRouters.GET("/pass/login", xiaomi.PassController{}.Login)
		defaultRouters.GET("/pass/captcha", xiaomi.PassController{}.Captcha)

		defaultRouters.GET("/pass/registerStep1", xiaomi.PassController{}.RegisterStep1)
		defaultRouters.GET("/pass/registerStep2", xiaomi.PassController{}.RegisterStep2)
		defaultRouters.GET("/pass/registerStep3", xiaomi.PassController{}.RegisterStep3)
		defaultRouters.GET("/pass/sendCode", xiaomi.PassController{}.SendCode)
		defaultRouters.GET("/pass/validateSmsCode", xiaomi.PassController{}.ValidateSmsCode)
		defaultRouters.POST("/pass/doRegister", xiaomi.PassController{}.DoRegister)
		defaultRouters.POST("/pass/doLogin", xiaomi.PassController{}.DoLogin)
		defaultRouters.GET("/pass/loginOut", xiaomi.PassController{}.LoginOut)
		//判断用户权限
		defaultRouters.GET("/buy/checkout", middlewares.InitUserAuthMiddleware, xiaomi.BuyController{}.Checkout) //判断用户权限
		defaultRouters.POST("/buy/doCheckout", middlewares.InitUserAuthMiddleware, xiaomi.BuyController{}.DoCheckout)
		defaultRouters.GET("/buy/pay", middlewares.InitUserAuthMiddleware, xiaomi.BuyController{}.Pay)
		defaultRouters.GET("/buy/orderPayStatus", middlewares.InitUserAuthMiddleware, xiaomi.BuyController{}.OrderPayStatus)

		defaultRouters.POST("/address/addAddress", middlewares.InitUserAuthMiddleware, xiaomi.AddressController{}.AddAddress)
		defaultRouters.POST("/address/editAddress", middlewares.InitUserAuthMiddleware, xiaomi.AddressController{}.EditAddress)
		defaultRouters.GET("/address/changeDefaultAddress", middlewares.InitUserAuthMiddleware, xiaomi.AddressController{}.ChangeDefaultAddress)
		defaultRouters.GET("/address/getOneAddressList", middlewares.InitUserAuthMiddleware, xiaomi.AddressController{}.GetOneAddressList)

		defaultRouters.GET("/alipay", middlewares.InitUserAuthMiddleware, xiaomi.AlipayController{}.Alipay)
		defaultRouters.POST("/alipayNotify", xiaomi.AlipayController{}.AlipayNotify)
		defaultRouters.GET("/alipayReturn", middlewares.InitUserAuthMiddleware, xiaomi.AlipayController{}.AlipayReturn)

		defaultRouters.GET("/wxpay", middlewares.InitUserAuthMiddleware, xiaomi.WxpayController{}.Wxpay)
		defaultRouters.POST("/wxpay/notify", xiaomi.WxpayController{}.WxpayNotify)

		defaultRouters.GET("/user", middlewares.InitUserAuthMiddleware, xiaomi.UserController{}.Index)
		defaultRouters.GET("/user/order", middlewares.InitUserAuthMiddleware, xiaomi.UserController{}.OrderList)
		defaultRouters.GET("/user/orderinfo", middlewares.InitUserAuthMiddleware, xiaomi.UserController{}.OrderInfo)
	}

}
