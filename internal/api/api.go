package api

import (
	"github.com/wb-go/wbf/ginext"

	"shortener/internal/api/handlers"
)

func SetupRoutes(h *handlers.Handler, engine *ginext.Engine) {

	engine.Use(ginext.Logger(), ginext.Recovery())
	engine.LoadHTMLGlob("web/*.html")

	engine.POST("/shorten", h.CreateShortLink)
	engine.GET("/s/:short_url", h.RedirectFromNewLink)
	engine.GET("/analytics/:short_url", h.GetAnalytics)
	engine.GET("/analytics_aggregate/:short_url", h.AnalyticsAggregate)
	engine.GET("/", h.GetHome)
}
