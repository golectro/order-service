package route

import "github.com/gin-gonic/gin"

func (c *RouteConfig) RegisterCartRoutes(rg *gin.RouterGroup) {
	cart := rg.Group("/carts")

	cart.GET("/", c.AuthMiddleware, c.CartController.GetCart)
	cart.POST("/", c.AuthMiddleware, c.CartController.CreateCart)
	cart.POST("/items", c.AuthMiddleware, c.CartController.AddItemToCart)
	cart.PUT("/items/:item_id", c.AuthMiddleware, c.CartController.UpdateCartItem)
	cart.DELETE("/items/:item_id", c.AuthMiddleware, c.CartController.RemoveItemFromCart)
}
