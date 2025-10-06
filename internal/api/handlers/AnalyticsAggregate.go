package handlers

import (
	"errors"
	"net/http"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/redis"
	"github.com/wb-go/wbf/zlog"

	"shortener/internal/model"
)

func (h *Handler) AnalyticsAggregate(c *ginext.Context) {
	mode := c.Query("aggregate_by")

	shortLink := c.Param("short_url")

	var link model.LinkInRepo
	link, err := h.Cache.Get(c.Request.Context(), shortLink)
	if err != nil {
		link, err = h.DB.GetLinkByNewLink(c.Request.Context(), shortLink)
		if err != nil {
			zlog.Logger.Error().Msg(err.Error())
			c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
			return
		}

		if errors.Is(err, redis.NoMatches) {
			err = h.Cache.Set(c.Request.Context(), link)
			if err != nil {
				zlog.Logger.Error().Msg(err.Error())
			}
			zlog.Logger.Info().Msgf("Set link in cache: %s", link.ShortLink)
		}
	} else {
		zlog.Logger.Info().Msgf("Load link from cache: %s", link.ShortLink)
	}

	data, err := h.DB.GetAggregateAnalytics(c.Request.Context(), link.Id, mode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ginext.H{
		"short_link": shortLink,
		"results":    data,
	})
}
