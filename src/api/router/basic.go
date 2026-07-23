package router

import (
	"github.com/gin-gonic/gin"

	"go-clean-api-boilerplate/api/handler"
	"go-clean-api-boilerplate/config"
)

const GetByFilterExp string = "/get-by-filter"

func File(r *gin.RouterGroup, cfg *config.Config) {
	h := handler.NewFileHandler(cfg)

	r.POST("/", h.Create)
	r.PUT("/:id", h.Update)
	r.DELETE("/:id", h.Delete)
	r.GET("/:id", h.GetById)
	r.POST(GetByFilterExp, h.GetByFilter)
}

// Item is the sample router paired with handler.ItemHandler. Copy this
// function (and add a matching group in api/api.go) when adding a new
// plain CRUD resource.
func Item(r *gin.RouterGroup, cfg *config.Config) {
	h := handler.NewItemHandler(cfg)

	r.POST("/", h.Create)
	r.PUT("/:id", h.Update)
	r.DELETE("/:id", h.Delete)
	r.GET("/:id", h.GetById)
	r.POST(GetByFilterExp, h.GetByFilter)
}
