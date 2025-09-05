//go:build wireinject
// +build wireinject

package injector

import (
	"ArthaFreestyle/go-fiber/app"
	"ArthaFreestyle/go-fiber/controller"
	"ArthaFreestyle/go-fiber/repository"
	"ArthaFreestyle/go-fiber/service"

	"github.com/go-playground/validator"
	"github.com/google/wire"
)

func InitializedService() controller.Controller {
	wire.Build(
		app.NewDB,
		validator.New,
		repository.NewUsersRepository,
		service.NewUserService,
		controller.NewController,
	)

	return nil
}