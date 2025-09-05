package service

import (
	"context"
	"ArthaFreestyle/go-fiber/model/web"
)
type PekerjaanAlumniService interface{
	Create(ctx context.Context, request web.PekerjaanAlumniRequest) web.PekerjaanAlumniResponse
	Update(ctx context.Context, request web.PekerjaanAlumniUpdateRequest) web.PekerjaanAlumniResponse
	Delete(ctx context.Context, PekerjaanAlumniId int64)
	FindById(ctx context.Context, PekerjaanAlumniId int64) web.PekerjaanAlumniResponse
	FindAll(ctx context.Context) []web.PekerjaanAlumniResponse
}