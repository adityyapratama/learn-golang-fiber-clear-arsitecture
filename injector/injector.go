//go:build wireinject
// +build wireinject

package injector

import (
	"ArthaFreestyle/go-fiber/app"
	"ArthaFreestyle/go-fiber/controller"
	"ArthaFreestyle/go-fiber/repository"
	"ArthaFreestyle/go-fiber/service"
	"github.com/google/wire"
)

func InitializedService() *controller.AppController {
	wire.Build(
		app.NewDB,
		app.NewValidator,
		repository.NewUsersRepository,
		repository.NewAlumniRepository,
		repository.NewPekerjaanAlumniRepository,
		service.NewUserService,
		service.NewAlumniService,
		service.NewPekerjaanAlumniService,
		controller.NewUserController,
		controller.NewAlumniController,
		controller.NewPekerjaanAlumniController,
		controller.NewAppController,
	)

	return nil
}