package route

import "github.com/gin-gonic/gin"

func (c *RouteConfig) RegisterOrderRoutes(rg *gin.RouterGroup) {
	order := rg.Group("/orders")

	order.GET("/", c.AuthMiddleware, c.OrderController.GetOrders)
	order.POST("/", c.AuthMiddleware, c.OrderController.CreateOrder)
}
