package service

import (
	"ArthaFreestyle/go-fiber/helper"
	"ArthaFreestyle/go-fiber/model/domain"
	"ArthaFreestyle/go-fiber/model/web"
	"ArthaFreestyle/go-fiber/repository"
	"context"
	"database/sql"

	"github.com/go-playground/validator"
)

type PekerjaanAlumniServiceImpl struct{
	PekerjaanAlumniRespository repository.PekerjaanAlumniRepository
	DB *sql.DB
	validate validator.Validate
}

func (service *PekerjaanAlumniServiceImpl) Create(ctx context.Context,request web.PekerjaanAlumniRequest) web.PekerjaanAlumniResponse{
	err := service.validate.Struct(request)
	if err != nil {
		panic(err)
	}

	tx,err := service.DB.Begin()
	if err != nil {
		panic(err)
	}
	PekerjaanAlumni := domain.PekerjaanAlumni{
		AlumniId: request.AlumniId,
		NamaPerusahaan: request.NamaPerusahaan,
		PosisiJabatan: request.PosisiJabatan,
		BidangIndustri: request.BidangIndustri,
		LokasiKerja: request.LokasiKerja,
		GajiRange: request.GajiRange,
		TanggalMulai: request.TanggalMulai,
		TanggalSelesai: request.TanggalSelesai,
		StatusPekerjaan: request.StatusPekerjaan,
		Deskripsi: request.Deskripsi,

	}
	PekerjaanAlumni = service.PekerjaanAlumniRespository.Save(ctx,tx,PekerjaanAlumni)
}