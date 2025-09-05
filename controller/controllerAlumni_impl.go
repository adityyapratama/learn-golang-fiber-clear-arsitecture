package controller

import (
	"ArthaFreestyle/go-fiber/model/web"
	"ArthaFreestyle/go-fiber/service"
	"context"
	"strconv"
	"github.com/gofiber/fiber/v2"
)

type ControllerAlumniImpl struct{
	service service.AlumniService
}

func NewAlumniController(service service.AlumniService) AlumniController {
	return &ControllerAlumniImpl{
		service: service,
	}
}

func (controller *ControllerAlumniImpl) Create(C *fiber.Ctx) error{
	var request web.AlumniRequest
	if err := C.BodyParser(&request); err != nil{
		return C.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error":err.Error()})
	}
	Alumni := controller.service.Create(context.Background(),request)
	return C.Status(fiber.StatusCreated).JSON(Alumni)
}

func (Controller *ControllerAlumniImpl) Update(C *fiber.Ctx) error{
	id,err := strconv.ParseInt(C.Params("id"),10,64)
	if err != nil {
		return C.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error":"Invalid Alumni ID"})
	}
	var request web.AlumniUpdateRequest
	if err := C.BodyParser(&request); err != nil{
		return C.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error":err.Error()})
	}
	request.Id = id
	Alumni := Controller.service.Update(context.Background(),request)
	return C.Status(fiber.StatusAccepted).JSON(Alumni)
}

func (Controller *ControllerAlumniImpl) Delete(C *fiber.Ctx) error{
	id,err := strconv.ParseInt(C.Params("id"),10,64)
	if err != nil {
		return C.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error":"Invalid Alumni ID"})
	}
	Controller.service.Delete(context.Background(),id)
	return C.Status(fiber.StatusOK).JSON(fiber.Map{"message":"alumni deleted"})
}

func (Controller *ControllerAlumniImpl) FindById(C *fiber.Ctx) error{
	id,err := strconv.ParseInt(C.Params("id"),10,64)
	if err != nil {
		return C.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error":"Invalid user ID"})
	}
	Alumni,err := Controller.service.FindById(context.Background(),id)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound,err.Error())
	}
	return C.Status(fiber.StatusOK).JSON(Alumni)
}

func (Controller *ControllerAlumniImpl) FindAll(C *fiber.Ctx) error{
	Alumnis := Controller.service.FindAll(context.Background())
	return C.Status(fiber.StatusOK).JSON(Alumnis)
}