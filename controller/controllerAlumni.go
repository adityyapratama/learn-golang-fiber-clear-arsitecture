package controller

import (
	"github.com/gofiber/fiber/v2"
)


type AlumniController interface{
	Create(C *fiber.Ctx) error
	Update(C *fiber.Ctx) error
	Delete(C *fiber.Ctx) error
	FindById(C *fiber.Ctx) error
	FindAll(C *fiber.Ctx) error
}