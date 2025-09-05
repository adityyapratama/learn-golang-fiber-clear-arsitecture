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

type AlumniServiceImpl struct{
	AlumniRepository repository.AlumniRepository
	DB *sql.DB
	validate *validator.Validate
}

func NewAlumniService(AlumniRepository repository.AlumniRepository,DB *sql.DB,validate *validator.Validate) AlumniService{
	return &AlumniServiceImpl{
		AlumniRepository: AlumniRepository,
		DB: DB,
		validate: validate,
	}
}

func (service *AlumniServiceImpl) Create(ctx context.Context,request web.AlumniRequest) web.AlumniResponse {
	err:= service.validate.Struct(request)
	if err != nil {
		panic(err)
	}
	tx,err := service.DB.Begin()
	if err != nil {
		panic(err)
	}
	defer helper.CommitOrRollback(tx)
	Alumni := domain.Alumni{
		Nim: request.Nim,
		Nama: request.Nama,
		Jurusan: request.Jurusan,
		Angkatan: request.Angkatan,
		Tahun_lulus: request.Tahun_lulus,
		Email: request.Email,
		No_telepon: request.No_telepon,
		Alamat: request.Alamat,
	}
	Alumni = service.AlumniRepository.Save(ctx,tx,Alumni)

	return helper.ToAlumniResponse(Alumni)
}

func (service *AlumniServiceImpl) Update(ctx context.Context, request web.AlumniUpdateRequest) web.AlumniResponse{
	err := service.validate.Struct(request)
	if err != nil {
		panic(err)
	}
	tx,err := service.DB.Begin()
	if err != nil {
		panic(err)
	}
	defer helper.CommitOrRollback(tx)

	Alumni := domain.Alumni{
		Id: request.Id,
		Nim: request.Nim,
		Nama: request.Nama,
		Jurusan: request.Jurusan,
		Angkatan: request.Angkatan,
		Tahun_lulus: request.Angkatan,
		Email: request.Email,
		No_telepon: request.No_telepon,
		Alamat: request.No_telepon,
	}
	Alumni = service.AlumniRepository.Update(ctx,tx,Alumni)

	return helper.ToAlumniResponse(Alumni)
}

func (service *AlumniServiceImpl) Delete(ctx context.Context, AlumniId int64){
	tx,err := service.DB.Begin()
	if err != nil {
		panic(err)
	}
	defer helper.CommitOrRollback(tx)
	service.AlumniRepository.Delete(ctx,tx,AlumniId)
}

func (service *AlumniServiceImpl) FindById(ctx context.Context, AlumniId int64) (web.AlumniResponse,error){
	tx,err := service.DB.Begin()
	if err != nil {
		panic(err)
	}
	defer helper.CommitOrRollback(tx)
	Alumni,err := service.AlumniRepository.FindById(ctx,tx,AlumniId)
	if err != nil {
		return helper.ToAlumniResponse(Alumni),errors.New("alumni not found")
	}

	return helper.ToAlumniResponse(Alumni),nil
}

func (service *AlumniServiceImpl) FindAll(ctx context.Context) []web.AlumniResponse{
	tx,err := service.DB.Begin()
	if err != nil {
		panic(err)
	}
	defer helper.CommitOrRollback(tx)

	Alumnis := service.AlumniRepository.FindAll(ctx,tx)
	var AlumniResponses []web.AlumniResponse
	for _,Alumni := range Alumnis{
		AlumniResponses = append(AlumniResponses,helper.ToAlumniResponse(Alumni))
	}
	return AlumniResponses
}