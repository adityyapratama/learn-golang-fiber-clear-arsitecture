package controller

import (
	"ArthaFreestyle/go-fiber/model/web"
	"ArthaFreestyle/go-fiber/service"
	"context"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type ControllerUserImpl struct{
	service service.UserService
}

func NewUserController(service service.UserService) UserController {
	return &ControllerUserImpl{
		service: service,
	}
}

func(controller *ControllerUserImpl) Create(C *fiber.Ctx) error {
	var request web.UserRequest
	if err := C.BodyParser(&request); err != nil{
		return C.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error":err.Error()})
	}

	user:= controller.service.Create(context.Background(),request)
	return C.Status(fiber.StatusCreated).JSON(user)
}

func (controller *ControllerUserImpl)Update(C *fiber.Ctx) error {
	id,err := strconv.ParseInt(C.Params("id"),10,64)
	if err != nil {
		return C.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error":"Invalid user ID"})
	}
	var request web.UserUpdateRequest
	if err := C.BodyParser(&request); err != nil {
		return C.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error":err.Error()})
	}
	request.Id = id

	user := controller.service.Update(context.Background(),request)
	return C.Status(fiber.StatusOK).JSON(user)
}

func (controller *ControllerUserImpl)Delete(C *fiber.Ctx) error{
	id,err := strconv.ParseInt(C.Params("id"),10,64)
	if err != nil {
		return C.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error":err.Error()})
	}
	controller.service.Delete(context.Background(),id)
	return C.Status(fiber.StatusOK).JSON(fiber.Map{"message":"User deleted"})
}

func (controller *ControllerUserImpl)FindById(C *fiber.Ctx) error{
	id,err := strconv.ParseInt(C.Params("id"),10,64)
	if err != nil {
		return C.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error":"Invalid user ID"})
	}
	user := controller.service.FindById(context.Background(),id)
	return C.Status(fiber.StatusOK).JSON(user)
}

func (controller *ControllerUserImpl)FindAll(C *fiber.Ctx) error{
	users := controller.service.FindAll(context.Background())
	return C.Status(fiber.StatusOK).JSON(users)
}