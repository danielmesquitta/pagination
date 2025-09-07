package handler

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/danielmesquitta/pagination/internal/http/dto"
	"github.com/danielmesquitta/pagination/internal/model"
	"github.com/danielmesquitta/pagination/internal/pkg/httputil"
)

func ListArticlesCursor(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		limit := httputil.Clamp(httputil.AtoiDefault(q.Get("limit"), 20), 1, 100)
		after := q.Get("after")

		var rows *sql.Rows
		var err error

		if after == "" {
			rows, err = db.QueryContext(r.Context(),
				`SELECT id, title, created_at
         FROM articles
         ORDER BY created_at DESC, id DESC
         LIMIT ?`, limit)
		} else {
			ca, id, e := httputil.DecodeCursor(after)
			if e != nil {
				httputil.WriteError(w, http.StatusBadRequest, e)
				return
			}

			rows, err = db.QueryContext(r.Context(),
				`SELECT id, title, created_at
         FROM articles
         WHERE (created_at < ?) OR (created_at = ? AND id < ?)
         ORDER BY created_at DESC, id DESC
         LIMIT ?`, ca, ca, id, limit)
		}
		if err != nil {
			httputil.WriteInternalError(w, err)
			return
		}
		defer rows.Close()

		items := make([]model.Article, 0, limit)
		for rows.Next() {
			var a model.Article
			var createdAtSec int64
			if err := rows.Scan(&a.ID, &a.Title, &createdAtSec); err != nil {
				httputil.WriteInternalError(w, err)
				return
			}
			a.CreatedAt = time.Unix(createdAtSec, 0).UTC()
			items = append(items, a)
		}

		var next *string
		if len(items) == limit {
			c := httputil.EncodeCursor(items[len(items)-1].CreatedAt.Unix(), items[len(items)-1].ID)
			next = &c
			httputil.AddLink(w, r, map[string]string{"after": *next, "limit": strconv.Itoa(limit)}, "next")
		}

		httputil.WriteJSON(w, dto.CursorResp[model.Article]{Data: items, NextCursor: next})
	}
}
