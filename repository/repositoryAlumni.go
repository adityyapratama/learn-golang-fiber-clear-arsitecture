package repository

import (
	"ArthaFreestyle/go-fiber/model/domain"
	"context"
	"database/sql"
)

type AlumniRepository interface{
	Save(Ctx context.Context,tx *sql.Tx,Alumni domain.Alumni) domain.Alumni
	Update(Ctx context.Context, tx *sql.Tx, Alumni domain.Alumni) domain.Alumni
	Delete(Ctx context.Context, tx *sql.Tx, AlumniId int64)
	FindById(Ctx context.Context, tx *sql.Tx, AlumniId int64) (domain.Alumni,error)
	FindAll(Ctx context.Context, tx *sql.Tx) []domain.Alumni
}