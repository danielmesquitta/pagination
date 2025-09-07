package main

import (
	"net/http"
	"time"

	"github.com/danielmesquitta/pagination/internal/db"
	"github.com/danielmesquitta/pagination/internal/http/handler"
)

func main() {
	db, err := db.Init()
	if err != nil {
		panic(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/articles/cursor", handler.ListArticlesCursor(db))
	mux.Handle("/articles/page", handler.ListArticlesPage(db))

	srv := &http.Server{Addr: ":8080", Handler: mux, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second}
	if err := srv.ListenAndServe(); err != nil {
		panic(err)
	}
}
