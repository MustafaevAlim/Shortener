package model

import "time"

type LinkInCreate struct {
	ShortLink  string `json:"short_link"`
	OriginLink string `json:"origin_link"`
}

type LinkInRepo struct {
	Id         int
	ShortLink  string
	OriginLink string
	CountVisit int
}

type VisitInRepo struct {
	Id        int
	Link_id   int
	UserAgent string
	VisitTime time.Time
}

type LinkAnalytics struct {
	ShortLink string      `json:"short_link"`
	Count     int         `json:"visit_count"`
	Data      []VisitData `json:"data"`
}

type VisitData struct {
	UserAgent string    `json:"user_agent"`
	VisitTime time.Time `json:"visit_time"`
}

type AggregateData struct {
	Key        string `json:"key"`
	VisitCount int    `json:"visit_count"`
}
