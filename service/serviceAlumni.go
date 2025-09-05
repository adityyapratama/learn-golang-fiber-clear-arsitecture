package service

import (
	"context"
	"ArthaFreestyle/go-fiber/model/web"
)
type AlumniService interface{
	Create(ctx context.Context, request web.AlumniRequest) web.AlumniResponse
	Update(ctx context.Context, request web.AlumniUpdateRequest) web.AlumniResponse
	Delete(ctx context.Context, AlumniId int64)
	FindById(ctx context.Context, AlumniId int64) (web.AlumniResponse,error)
	FindAll(ctx context.Context) []web.AlumniResponse
}