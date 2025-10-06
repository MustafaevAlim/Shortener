package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/wb-go/wbf/dbpg"
	"github.com/wb-go/wbf/zlog"

	"shortener/internal/model"
)

type Updater interface {
	LinkCountIncrement(ctx context.Context, nl string) error
}

type Creator interface {
	CreateNewLink(ctx context.Context, l model.LinkInCreate) (string, error)
	CreateNewVisit(ctx context.Context, v model.VisitInRepo) (int, error)
}

type Getter interface {
	GetAggregateAnalytics(ctx context.Context, linkId int, mode string) ([]model.AggregateData, error)
	GetAnalytics(ctx context.Context, linkId int) ([]model.VisitData, error)
	GetLinkByNewLink(ctx context.Context, nl string) (model.LinkInRepo, error)
}

type Storager interface {
	Creator
	Getter
	Updater
}

type Storage struct {
	DB *dbpg.DB
}

func NewStorage(dsn string) (*Storage, error) {
	opts := dbpg.Options{
		MaxOpenConns:    10,
		MaxIdleConns:    10,
		ConnMaxLifetime: 1 * time.Minute,
	}
	db, err := dbpg.New(dsn, nil, &opts)
	if err != nil {
		return nil, err
	}
	return &Storage{DB: db}, nil
}

func (s *Storage) CreateNewLink(ctx context.Context, l model.LinkInCreate) (string, error) {
	query := `INSERT INTO link (origin_link, short_link, count_visit)
				VALUES ($1, $2, 0);`
	_, err := s.DB.ExecContext(ctx, query, l.OriginLink, l.ShortLink)
	if err != nil {
		return "", err
	}
	zlog.Logger.Info().Msgf("Create short link: %s from origin link: %s", l.ShortLink, l.OriginLink)
	return l.ShortLink, nil
}

func (s *Storage) CreateNewVisit(ctx context.Context, v model.VisitInRepo) (int, error) {
	query := `INSERT INTO visit (link_id, user_agent, visit_time)
				VALUES ($1, $2, $3);`
	_, err := s.DB.ExecContext(ctx, query, v.Link_id, v.UserAgent, v.VisitTime)
	if err != nil {
		return 0, err
	}
	zlog.Logger.Info().Msgf("Create new visit by link_id: %d", v.Link_id)

	return v.Link_id, nil
}

func (s *Storage) GetLinkByNewLink(ctx context.Context, nl string) (model.LinkInRepo, error) {
	query := `SELECT link_id, origin_link, short_link, count_visit
				FROM link
				WHERE short_link=$1;`
	res, err := s.DB.QueryContext(ctx, query, nl)
	if err != nil {
		return model.LinkInRepo{}, err
	}
	defer res.Close()

	var l model.LinkInRepo
	if res.Next() {
		err := res.Scan(&l.Id, &l.OriginLink, &l.ShortLink, &l.CountVisit)
		if err != nil {
			return model.LinkInRepo{}, err
		}
	}

	return l, nil

}

func (s *Storage) LinkCountIncrement(ctx context.Context, nl string) error {
	query := `UPDATE link
				SET count_visit=count_visit+1
				WHERE short_link=$1`
	_, err := s.DB.ExecContext(ctx, query, nl)
	if err != nil {
		return err
	}
	return nil
}

func (s *Storage) GetAnalytics(ctx context.Context, linkId int) ([]model.VisitData, error) {
	query := `SELECT user_agent, visit_time
				FROM 
					 visit INNER JOIN link
					 ON link.link_id = visit.link_id
				WHERE visit.link_id=$1`
	res, err := s.DB.QueryContext(ctx, query, linkId)
	if err != nil {
		return nil, err
	}
	defer res.Close()

	data := make([]model.VisitData, 0)
	for res.Next() {
		var vs model.VisitData

		err := res.Scan(&vs.UserAgent, &vs.VisitTime)
		if err != nil {
			return nil, err
		}
		data = append(data, vs)
	}
	return data, nil
}

func (s *Storage) GetAggregateAnalytics(ctx context.Context, linkId int, mode string) ([]model.AggregateData, error) {
	query := getQueryFromMode(mode)
	if query == "" {
		return nil, fmt.Errorf("mode not allowed")
	}

	rows, err := s.DB.QueryContext(ctx, query, linkId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]model.AggregateData, 0)
	for rows.Next() {
		var item model.AggregateData
		err := rows.Scan(&item.Key, &item.VisitCount)
		if err != nil {
			return nil, err
		}
		result = append(result, item)

	}

	return result, nil

}

func getQueryFromMode(mode string) string {
	var query string
	switch mode {
	case "user_agent":
		query = `SELECT v.user_agent AS key, COUNT(*) AS visit_count
				 FROM visit v
				 WHERE link_id=$1
				 GROUP BY v.user_agent
				 ORDER BY visit_count DESC;`
	case "day":
		query = `SELECT TO_CHAR(v.visit_time, 'YYYY-MM-DD') AS key, COUNT(*) AS visit_count
				 FROM visit v
				 WHERE link_id=$1
				 GROUP BY key
				 ORDER BY key;`
	case "month":
		query = `SELECT TO_CHAR(v.visit_time, 'YYYY-MM') AS key, COUNT(*) AS visit_count
				 FROM visit v
				 WHERE link_id=$1
				 GROUP BY key
				 ORDER BY key;`
	default:
		query = ""
	}
	return query
}
