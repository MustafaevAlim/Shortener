package handlers

import (
	"net/http"
	"time"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"

	"shortener/internal/model"
)

func (h *Handler) RedirectFromNewLink(c *ginext.Context) {
	shortLink := c.Param("short_url")
	l, err := h.DB.GetLinkByNewLink(c.Request.Context(), shortLink)
	if err != nil {
		zlog.Logger.Error().Msg(err.Error())
		c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		return
	}

	ua := c.GetHeader("User-Agent")

	v := model.VisitInRepo{
		UserAgent: ua,
		Link_id:   l.Id,
		VisitTime: time.Now(),
	}

	_, err = h.DB.CreateNewVisit(c.Request.Context(), v)
	if err != nil {
		zlog.Logger.Error().Msg(err.Error())
		c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		return
	}

	err = h.DB.LinkCountIncrement(c.Request.Context(), l.ShortLink)
	if err != nil {
		zlog.Logger.Error().Msg(err.Error())
	}

	c.Redirect(http.StatusFound, l.OriginLink)
}
