package db

import (
	"context"
	"log"

	"github.com/jackc/pgx/v4"
)

type Database struct {
	Conn *pgx.Conn
}

func New(dsn string) (*Database, error) {
	ctx := context.Background()

	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return nil, err
	}

	log.Println("Conexión a CockroachDB exitosa ✅")

	return &Database{
		Conn: conn,
	}, nil
}

func (db *Database) Close() {
	db.Conn.Close(context.Background())
}
