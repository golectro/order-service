package route

import (
	"github.com/golectro/order-service/internal/delivery/http"

	"github.com/gin-gonic/gin"
	"github.com/minio/minio-go/v7"
	"github.com/spf13/viper"
)

type RouteConfig struct {
	App               *gin.Engine
	Minio             *minio.Client
	AuthMiddleware    gin.HandlerFunc
	Viper             *viper.Viper
	SwaggerController *http.SwaggerController
	OrderController   *http.OrderController
	CartController    *http.CartController
}

func (c *RouteConfig) Setup() {
	api := c.App.Group("/api/v1")

	c.RegisterOrderRoutes(api)
	c.RegisterCartRoutes(api)
	c.RegisterSwaggerRoutes(c.App)
	c.RegisterCommonRoutes(c.App)
}
