package service

import (
	"ArthaFreestyle/go-fiber/repository"
	"database/sql"
	"github.com/go-playground/validator"
	"context"
	"ArthaFreestyle/go-fiber/model/web"
	"ArthaFreestyle/go-fiber/helper"
	"ArthaFreestyle/go-fiber/model/domain"
)

type UserServiceImpl struct{
	UserRepository repository.UserRepository
	DB *sql.DB
	validate validator.Validate
}

func NewUserService(UserRepository repository.UserRepository,DB *sql.DB,validate *validator.Validate) UserService {
	return &UserServiceImpl{
		UserRepository: UserRepository,
		DB: DB,
		validate: *validate,
	}
}

func (service *UserServiceImpl) Create(ctx context.Context,request web.UserRequest) web.UserResponse{
	err:= service.validate.Struct(request)
	if err != nil{
		panic(err)
	}
	tx,err := service.DB.Begin()
	if err != nil{
		panic(err)
	}
	defer helper.CommitOrRollback(tx)
	user := domain.Users{
		Username: request.Username,
	}
	user = service.UserRepository.Save(ctx,tx,user)
	return helper.ToUserResponse(user)
}

func (service *UserServiceImpl) Update(ctx context.Context, request web.UserUpdateRequest) web.UserResponse{
	err := service.validate.Struct(request)
	if err != nil {
		panic(err)
	}
	tx,err := service.DB.Begin()
	if err != nil{
		panic(err)
	}
	defer helper.CommitOrRollback(tx)
	user := domain.Users{
		Id: request.Id,
		Username: request.Name,
	}
	user = service.UserRepository.Update(ctx,tx,user)
	return helper.ToUserResponse(user)
}

func (service *UserServiceImpl) Delete(ctx context.Context, UserId int64){
	tx,err := service.DB.Begin()
	if err != nil{
		panic(err)
	}
	defer helper.CommitOrRollback(tx)
	service.UserRepository.Delete(ctx,tx,UserId)
}

func (service *UserServiceImpl) FindById(ctx context.Context,UserId int64) web.UserResponse{
	tx,err := service.DB.Begin()
	if err != nil{
		panic(err)
	}
	defer helper.CommitOrRollback(tx)
	user,err := service.UserRepository.FindById(ctx,tx,UserId)
	if err != nil {
		panic(err)
	}
	return helper.ToUserResponse(user)
}

func (service *UserServiceImpl) FindAll(ctx context.Context) []web.UserResponse{
	tx,err := service.DB.Begin()
	if err != nil {
		panic(err)
	}
	defer helper.CommitOrRollback(tx)
	Users := service.UserRepository.FindAll(ctx,tx)

	var UserResponses []web.UserResponse
	for _,user := range Users{
		UserResponses = append(UserResponses, helper.ToUserResponse(user))
	}
	return UserResponses
}