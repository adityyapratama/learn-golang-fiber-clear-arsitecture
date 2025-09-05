package controller

import (
	"ArthaFreestyle/go-fiber/model/web"
	"ArthaFreestyle/go-fiber/service"
	"context"
	"strconv"
	"github.com/gofiber/fiber/v2"
)

type ControllerPekerjaanAlumniImpl struct {
	service service.PekerjaanAlumniService
}

func NewPekerjaanAlumniController(service service.PekerjaanAlumniService) PekerjaanAlumniController {
	return &ControllerPekerjaanAlumniImpl{
		service: service,
	}
}

func (Controller *ControllerPekerjaanAlumniImpl) Create(C *fiber.Ctx) error {
	var request web.PekerjaanAlumniRequest
	if err := C.BodyParser(&request); err != nil{
		return C.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error":err.Error()})
	}
	PekerjaanAlumni := Controller.service.Create(context.Background(),request)
	return C.Status(fiber.StatusCreated).JSON(PekerjaanAlumni)
}

func (Controller *ControllerPekerjaanAlumniImpl) Update(C *fiber.Ctx) error{
	id,err := strconv.ParseInt(C.Params("id"),10,64)
	if err != nil {
		return C.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error":"Invalid Pekerjaan Alumni ID"})
	}
	var request web.PekerjaanAlumniUpdateRequest
	if err := C.BodyParser(&request); err != nil{
		return C.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error":err.Error()})
	}
	request.Id = id 
	Alumni,err := Controller.service.Update(context.Background(),request)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound,err.Error())
	}
	return C.Status(fiber.StatusOK).JSON(Alumni)
}

func (Controller *ControllerPekerjaanAlumniImpl) Delete(C *fiber.Ctx) error{
	id,err := strconv.ParseInt(C.Params("id"),10,64)
	if err != nil {
		return C.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error":"Invalid Pekerjaan Alumni ID"})
	}
	Controller.service.Delete(context.Background(),id)
	return C.Status(fiber.StatusOK).JSON(fiber.Map{"message":"pekerjaan alumni deleted"})
}

func (Controller *ControllerPekerjaanAlumniImpl) FindById(C *fiber.Ctx) error{
	id,err := strconv.ParseInt(C.Params("id"),10,64)
	if err != nil {
		return C.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error":"Invalid Pekerjaan Alumni ID"})
	}
	Alumni,err := Controller.service.FindById(context.Background(),id)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound,err.Error())
	}
	return C.Status(fiber.StatusOK).JSON(Alumni)
}

func (Controller *ControllerPekerjaanAlumniImpl) FindAll(C *fiber.Ctx) error{
	PekerjaanAlumnis := Controller.service.FindAll(context.Background())
	return C.Status(fiber.StatusOK).JSON(PekerjaanAlumnis)
}