package service

import (
	"ArthaFreestyle/go-fiber/model/web"
	"context"
)

type UserService interface{
	Create(ctx context.Context,request web.UserRequest) web.UserResponse
	Update(ctx context.Context,request web.UserUpdateRequest) web.UserResponse
	Delete(ctx context.Context,userId int64)
	FindById(ctx context.Context,userId int64) web.UserResponse
	FindAll(ctx context.Context) []web.UserResponse
}