package repository

import (
	"ArthaFreestyle/go-fiber/model/domain"
	"context"
	"database/sql"
)

type PekerjaanAlumniRepository interface{
	Save(ctx context.Context,tx *sql.Tx,PekerjaanAlumni domain.PekerjaanAlumni) (domain.PekerjaanAlumni)
	Update(ctx context.Context,tx *sql.Tx, PekerjaanAlumni domain.PekerjaanAlumni) (domain.PekerjaanAlumni,error)
	Delete(ctx context.Context,tx *sql.Tx, PekerjaanAlumniId int64)
	FindById(ctx context.Context,tx *sql.Tx, PekerjaanAlumniId int64) (domain.PekerjaanAlumni,error)
	FindAll(ctx context.Context,tx *sql.Tx) ([]domain.PekerjaanAlumni)
}