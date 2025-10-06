package handlers

import (
	"net/http"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"

	"shortener/internal/model"
)

func (h *Handler) GetAnalytics(c *ginext.Context) {
	sl := c.Param("short_url")

	var link model.LinkInRepo
	link, err := h.Cache.Get(c.Request.Context(), sl)

	if err != nil {
		link, err = h.DB.GetLinkByNewLink(c.Request.Context(), sl)
		if err != nil {
			zlog.Logger.Error().Msg(err.Error())
			c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
			return
		}

		err = h.Cache.Set(c.Request.Context(), link)
		if err != nil {
			zlog.Logger.Error().Msg(err.Error())
		}
		zlog.Logger.Info().Msgf("Set link in cache: %s", link.ShortLink)

	} else {
		zlog.Logger.Info().Msgf("Load link from cache: %s", link.ShortLink)
	}

	data, err := h.DB.GetAnalytics(c.Request.Context(), link.Id)
	if err != nil {
		zlog.Logger.Error().Msg(err.Error())

		c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		return
	}

	resp := model.LinkAnalytics{
		ShortLink: link.ShortLink,
		Count:     link.CountVisit,
		Data:      data,
	}
	c.JSON(http.StatusOK, resp)

}
