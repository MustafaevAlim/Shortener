package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"

	"shortener/internal/model"
)

func (h *Handler) CreateShortLink(c *ginext.Context) {
	originLink := c.Request.FormValue("old_link")
	if originLink == "" {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "empty old link"})
		return
	}

	shortLink := c.Request.FormValue("new_link")
	if shortLink == "" {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "empty new link"})
		return
	}

	l := model.LinkInCreate{
		ShortLink:  shortLink,
		OriginLink: originLink,
	}

	shortLink, err := h.DB.CreateNewLink(c.Request.Context(), l)
	if err != nil {
		zlog.Logger.Error().Msg(err.Error())
		if pgErr, ok := err.(*pq.Error); ok && pgErr.Code == "23505" {
			c.JSON(http.StatusConflict, gin.H{
				"error": "Такая короткая ссылка уже существует",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ginext.H{"result": shortLink})

}
