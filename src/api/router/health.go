package router

import (
	"github.com/gin-gonic/gin"

	"go-clean-api-boilerplate/api/handler"
)

func Health(r *gin.RouterGroup) {
	handler := handler.NewHealthHandler()

	r.GET("/", handler.Health)
}
