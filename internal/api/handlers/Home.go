package handlers

import (
	"net/http"

	"github.com/wb-go/wbf/ginext"
)

func (h *Handler) GetHome(c *ginext.Context) {
	c.HTML(http.StatusOK, "index.html", ginext.H{
		"title": "Главная страница",
	})
}
