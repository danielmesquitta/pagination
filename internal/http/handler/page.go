package handler

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/danielmesquitta/pagination/internal/http/dto"
	"github.com/danielmesquitta/pagination/internal/model"
	"github.com/danielmesquitta/pagination/internal/pkg/httputil"
	"golang.org/x/sync/errgroup"
)

func ListArticlesPage(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		q := r.URL.Query()
		page := httputil.AtoiDefault(q.Get("page"), 1)
		perPage := httputil.Clamp(httputil.AtoiDefault(q.Get("per_page"), 20), 1, 100)

		offset := (page - 1) * perPage

		g, gCtx := errgroup.WithContext(ctx)

		var totalCount int
		g.Go(func() error {
			rows, err := db.QueryContext(gCtx, `SELECT COUNT(*) FROM articles`)
			if err != nil {
				return err
			}
			defer rows.Close()
			if err := rows.Scan(&totalCount); err != nil {
				return err
			}
			return nil
		})

		var items []model.Article
		g.Go(func() error {
			rows, err := db.QueryContext(ctx,
				`SELECT id, title, created_at
				 FROM articles
				 ORDER BY created_at DESC, id DESC
				 LIMIT ? OFFSET ?`, perPage, offset)
			if err != nil {
				return err
			}
			defer rows.Close()

			for rows.Next() {
				var a model.Article
				var createdAtSec int64
				if err := rows.Scan(&a.ID, &a.Title, &createdAtSec); err != nil {
					return err
				}
				a.CreatedAt = time.Unix(createdAtSec, 0).UTC()
				items = append(items, a)
			}
			return nil
		})

		if err := g.Wait(); err != nil {
			httputil.WriteInternalError(w, err)
			return
		}

		totalPages := (totalCount + perPage - 1) / perPage

		httputil.WriteJSON(w, dto.PageResp[model.Article]{Data: items, Page: page, PerPage: perPage, TotalPages: totalPages})
	}
}
