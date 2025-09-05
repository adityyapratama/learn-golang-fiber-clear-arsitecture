package repository

import (
	"ArthaFreestyle/go-fiber/model/domain"
	"context"
	"database/sql"
	"errors"
)

type AlumniRepositoryImpl struct{}

func NewAlumniRepository() AlumniRepository {
	return &AlumniRepositoryImpl{}
}

func (repository *AlumniRepositoryImpl) Save(ctx context.Context,tx *sql.Tx,Alumni domain.Alumni) (domain.Alumni) {
	SQL := "insert into alumni(nim,nama,jurusan,angkatan,tahun_lulus,email,no_telepon,alamat) values($1,$2,$3,$4,$5,$6,$7,$8) returning id"
	var LastInsertId int64
	err := tx.QueryRowContext(ctx,SQL,Alumni.Nim,Alumni.Nama,Alumni.Jurusan,Alumni.Angkatan,Alumni.Tahun_lulus,Alumni.Email,Alumni.No_telepon,Alumni.Alamat).Scan(&LastInsertId)
	if err != nil {
		panic(err)
	}
	Alumni.Id = LastInsertId
	return Alumni
}

func (repository *AlumniRepositoryImpl) Update(ctx context.Context, tx *sql.Tx,Alumni domain.Alumni) (domain.Alumni){
	SQL := `
        UPDATE alumni
        SET nim=$1, nama=$2, jurusan=$3, angkatan=$4, tahun_lulus=$5,
            email=$6, no_telepon=$7, alamat=$8, updated_at=NOW()
        WHERE id=$9
    `
	_,err := tx.ExecContext(ctx,SQL,Alumni.Nim,Alumni.Nama,Alumni.Jurusan,Alumni.Angkatan,Alumni.Tahun_lulus,Alumni.Email,Alumni.No_telepon,Alumni.Alamat,Alumni.Id)
	if err != nil{
		panic(err)
	}

	return Alumni
}

func (repository *AlumniRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, AlumniId int64){
	SQL := `DELETE from alumni where id = $1`
	_,err := tx.ExecContext(ctx,SQL,AlumniId)
	if err != nil {
		panic(err)
	}
}

func (repository *AlumniRepositoryImpl) FindById(ctx context.Context, tx *sql.Tx, AlumniId int64) (domain.Alumni, error){
	SQL := `SELECT id,nim,nama,jurusan,angkatan,tahun_lulus,email,no_telepon,alamat from alumni where id = $1`
	rows,err := tx.QueryContext(ctx,SQL,AlumniId)
	if err != nil {
		panic(err)
	}
	defer rows.Close()
	Alumni := domain.Alumni{}
	if rows.Next() {
		err := rows.Scan(&Alumni.Id,&Alumni.Nim,&Alumni.Nama,&Alumni.Jurusan,&Alumni.Angkatan,&Alumni.Tahun_lulus,&Alumni.Email,&Alumni.No_telepon,&Alumni.Alamat)
		if err != nil {
			panic(err)
		}
		return Alumni,nil
	}else{
		return Alumni,errors.New("alumni not found")
	}
}

func (repository *AlumniRepositoryImpl) FindAll(ctx context.Context,tx *sql.Tx) []domain.Alumni{
	SQL := `SELECT id,nim,nama,jurusan,angkatan,tahun_lulus,email,no_telepon,alamat from alumni`
	rows,err := tx.QueryContext(ctx,SQL)
	if err != nil {
		panic(err)
	}
	defer rows.Close()
	var Alumnis []domain.Alumni
	for rows.Next() {
		Alumni := domain.Alumni{}
		err := rows.Scan(&Alumni.Id,&Alumni.Nim,&Alumni.Nama,&Alumni.Jurusan,&Alumni.Angkatan,&Alumni.Tahun_lulus,&Alumni.Email,&Alumni.No_telepon,&Alumni.Alamat)
		if err != nil {
			panic(err)
		}
		Alumnis = append(Alumnis,Alumni)
	}

	return Alumnis
}