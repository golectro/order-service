package route

import "github.com/gin-gonic/gin"

func (c *RouteConfig) RegisterCartRoutes(rg *gin.RouterGroup) {
	cart := rg.Group("/carts")

	cart.GET("/", c.AuthMiddleware, c.CartController.GetCart)
	cart.POST("/", c.AuthMiddleware, c.CartController.CreateCart)
	cart.POST("/:cartID/items", c.AuthMiddleware, c.CartController.AddItemToCart)
}
