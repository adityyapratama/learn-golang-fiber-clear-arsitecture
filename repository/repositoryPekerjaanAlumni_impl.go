package repository

import (
	"ArthaFreestyle/go-fiber/model/domain"
	"context"
	"database/sql"
	"errors"
)

type PekerjaanAlumniRepository_impl struct{

}

func (repository *PekerjaanAlumniRepository_impl) Save(ctx context.Context,tx *sql.Tx, PekerjaanAlumni domain.PekerjaanAlumni) domain.PekerjaanAlumni{
	SQL := `INSERT into pekerjaan_alumni(
	alumni_id,
	nama_perusahaan,
	posisi_jabatan,
	bidang_industri,
	lokasi_kerja,
	gaji_range,
	tanggal_mulai_kerja,
	tanggal_selesai_kerja,
	status_pekerjaan
	) values ($1,$2,$3,$4,$5,$6,$7,$8,$9) returning id`

	var LastInsertId int64

	err := tx.QueryRowContext(ctx,SQL,PekerjaanAlumni.AlumniId,PekerjaanAlumni.NamaPerusahaan,
		PekerjaanAlumni.PosisiJabatan,PekerjaanAlumni.BidangIndustri,PekerjaanAlumni.LokasiKerja,
		PekerjaanAlumni.GajiRange,PekerjaanAlumni.TanggalMulai,PekerjaanAlumni.TanggalSelesai,PekerjaanAlumni.StatusPekerjaan).Scan(&LastInsertId)
	
	if err != nil {
		panic(err)
	}

	PekerjaanAlumni.Id = LastInsertId

	return PekerjaanAlumni
}

func (repository *PekerjaanAlumniRepository_impl) Update(ctx context.Context, tx *sql.Tx, PekerjaanAlumni domain.PekerjaanAlumni) domain.PekerjaanAlumni{
	SQL := `UPDATE pekerjaan_alumni SET alumni_id=$1,
	nama_perusahaan = $2,
	posisi_jabatan=$3,
	bidang_industri=$4,
	lokasi_kerja=$5,
	gaji_range=$6,
	tanggal_mulai_kerja=$7,
	tanggal_selesai_kerja=$8,
	status_pekerjaan=$9,
	updated_at=NOW() 
	WHERE id = $10`

	_,err := tx.ExecContext(ctx,SQL,PekerjaanAlumni.AlumniId,PekerjaanAlumni.NamaPerusahaan,PekerjaanAlumni.PosisiJabatan,PekerjaanAlumni.BidangIndustri,PekerjaanAlumni.LokasiKerja,
		PekerjaanAlumni.GajiRange,PekerjaanAlumni.TanggalMulai,PekerjaanAlumni.TanggalSelesai,PekerjaanAlumni.StatusPekerjaan,PekerjaanAlumni.Id)

	if err != nil {
		panic(err)
	}

	return PekerjaanAlumni
}

func (repository *PekerjaanAlumniRepository_impl) Delete(ctx context.Context,tx *sql.Tx, PekerjaanAlumniId int64){
	SQL := `DELETE FROM pekerjaan_alumni where id=$1`

	_,err := tx.ExecContext(ctx,SQL,PekerjaanAlumniId)
	if err != nil {
		panic(err)
	}
}

func (repository *PekerjaanAlumniRepository_impl) FindById(ctx context.Context,tx *sql.Tx, PekerjaanAlumniId int64) (domain.PekerjaanAlumni,error) {
	SQL := `SELECT * from pekerjaan_alumni where id=$1`

	rows,err := tx.QueryContext(ctx,SQL,PekerjaanAlumniId)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	PekerjaanAlumni := domain.PekerjaanAlumni{}
	if rows.Next(){
		err := rows.Scan(&PekerjaanAlumni.Id,&PekerjaanAlumni.AlumniId,&PekerjaanAlumni.NamaPerusahaan,&PekerjaanAlumni.PosisiJabatan,&PekerjaanAlumni.BidangIndustri,
		&PekerjaanAlumni.LokasiKerja,&PekerjaanAlumni.GajiRange,&PekerjaanAlumni.TanggalMulai,&PekerjaanAlumni.TanggalSelesai,&PekerjaanAlumni.StatusPekerjaan)
		if err != nil {
			panic(err)
		}
		return PekerjaanAlumni,nil
	}else{
		return PekerjaanAlumni,errors.New("pekerjaan alumni not found")
	}
}

func (repository *PekerjaanAlumniRepository_impl) FindAll(ctx context.Context,tx *sql.Tx) ([]domain.PekerjaanAlumni){
	SQL := `SELECT * from pekerjaan_alumni`

	rows,err := tx.QueryContext(ctx,SQL)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	var PekerjaanAlumnis []domain.PekerjaanAlumni
	for rows.Next() {
		PekerjaanAlumni := domain.PekerjaanAlumni{}
		err := rows.Scan(&PekerjaanAlumni.Id,&PekerjaanAlumni.AlumniId,&PekerjaanAlumni.NamaPerusahaan,&PekerjaanAlumni.PosisiJabatan,&PekerjaanAlumni.BidangIndustri,
		&PekerjaanAlumni.LokasiKerja,&PekerjaanAlumni.GajiRange,&PekerjaanAlumni.TanggalMulai,&PekerjaanAlumni.TanggalSelesai,&PekerjaanAlumni.StatusPekerjaan)
		if err != nil {
			panic(err)
		}
		PekerjaanAlumnis = append(PekerjaanAlumnis, PekerjaanAlumni)
	}
	return PekerjaanAlumnis
}