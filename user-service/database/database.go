package database

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DatabaseContainer struct {
	db *pgxpool.Pool
}

func NewDatabaseContainer(DB_URL string) (*DatabaseContainer, error) {
	db, err := pgxpool.New(context.Background(), DB_URL)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	if err = db.Ping(context.Background()); err != nil {
		log.Println(err)
		db.Close()
		return nil, err
	}
	return &DatabaseContainer{db: db}, nil
}

func (d *DatabaseContainer) Close() {
	d.db.Close()
}
