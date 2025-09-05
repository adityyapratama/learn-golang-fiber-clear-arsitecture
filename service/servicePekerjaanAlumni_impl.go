package service

import (
	"ArthaFreestyle/go-fiber/helper"
	"ArthaFreestyle/go-fiber/model/domain"
	"ArthaFreestyle/go-fiber/model/web"
	"ArthaFreestyle/go-fiber/repository"
	"context"
	"database/sql"
	"errors"

	"github.com/go-playground/validator"
)

type PekerjaanAlumniServiceImpl struct{
	PekerjaanAlumniRespository repository.PekerjaanAlumniRepository
	DB *sql.DB
	validate *validator.Validate
}

func NewPekerjaanAlumniService(PekerjaanAlumniRepository repository.PekerjaanAlumniRepository,DB *sql.DB,validate *validator.Validate) PekerjaanAlumniService {
	return &PekerjaanAlumniServiceImpl{
		PekerjaanAlumniRespository: PekerjaanAlumniRepository,
		DB: DB,
		validate: validate,
	}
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
	defer helper.CommitOrRollback(tx)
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

	return helper.ToPekerjaanAlumniResponse(PekerjaanAlumni)
}

func (service *PekerjaanAlumniServiceImpl) Update(ctx context.Context,request web.PekerjaanAlumniUpdateRequest) (web.PekerjaanAlumniResponse,error){
	err := service.validate.Struct(request)
	if err != nil {
		panic(err)
	}
	tx,err := service.DB.Begin()
	if err != nil {
		panic(err)
	}
	defer helper.CommitOrRollback(tx)
	PekerjaanAlumni := domain.PekerjaanAlumni{
		Id: request.Id,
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
	PekerjaanAlumni,err = service.PekerjaanAlumniRespository.Update(ctx,tx,PekerjaanAlumni)
	if err != nil {
		return helper.ToPekerjaanAlumniResponse(PekerjaanAlumni),errors.New("pekerjaan alumni not found")
	}

	return helper.ToPekerjaanAlumniResponse(PekerjaanAlumni),nil
}

func (service *PekerjaanAlumniServiceImpl) Delete(ctx context.Context,PekerjaanAlumniId int64) {
	tx,err := service.DB.Begin()
	if err != nil {
		panic(err)
	}
	defer helper.CommitOrRollback(tx)
	service.PekerjaanAlumniRespository.Delete(ctx,tx,PekerjaanAlumniId)
}

func (service *PekerjaanAlumniServiceImpl) FindById(ctx context.Context,PekerjaanAlumniId int64) (web.PekerjaanAlumniResponse,error) {
	tx,err := service.DB.Begin()
	if err != nil {
		panic(err)
	}
	defer helper.CommitOrRollback(tx)
	PekerjaanAlumni,err := service.PekerjaanAlumniRespository.FindById(ctx,tx,PekerjaanAlumniId)
	if err != nil {
		return helper.ToPekerjaanAlumniResponse(PekerjaanAlumni),errors.New("pekerjaan alumni tidak ditemukan")
	}
	return helper.ToPekerjaanAlumniResponse(PekerjaanAlumni),nil
}

func (service *PekerjaanAlumniServiceImpl) FindAll(ctx context.Context) []web.PekerjaanAlumniResponse{
	tx,err := service.DB.Begin()
	if err != nil {
		panic(err)
	}
	defer helper.CommitOrRollback(tx)
	PekerjaanAlumnis := service.PekerjaanAlumniRespository.FindAll(ctx,tx)
	var PekerjaanAlumniResponses []web.PekerjaanAlumniResponse

	for _,PekerjaanAlumni := range PekerjaanAlumnis{
		PekerjaanAlumniResponses = append(PekerjaanAlumniResponses, helper.ToPekerjaanAlumniResponse(PekerjaanAlumni))
	}
	return PekerjaanAlumniResponses
}