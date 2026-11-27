package handler

import (
	"log/slog"
	"prime-generator/db"
)

type Handler struct {
	db *db.DB
}

func NewHandler(database ...*db.DB) *Handler {
	var sqliteDB *db.DB
	if len(database) > 0 && database[0] != nil {
		sqliteDB = database[0]
	} else {
		var err error
		sqliteDB, err = db.InitSQLite("primes.db")
		if err != nil {
			slog.Error("failed to initialize sqlite database", "error", err)
		}
	}

	return &Handler{
		db: sqliteDB,
	}
}

func (h *Handler) GetDB() *db.DB {
	return h.db
}
