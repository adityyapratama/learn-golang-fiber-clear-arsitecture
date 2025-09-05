package app

import (
	"ArthaFreestyle/go-fiber/controller"
	"github.com/gofiber/fiber/v2"
)

func NewRouter(C controller.AppController) *fiber.App{
	app := fiber.New(fiber.Config{
        Prefork: true,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
        
        code := fiber.StatusInternalServerError

        if e, ok := err.(*fiber.Error); ok {
            code = e.Code
        }

        return c.Status(code).JSON(fiber.Map{
            "error":   true,
            "message": err.Error(),
        })
    },
    })

	app.Post("/users",C.UserController.Create)
	app.Put("/users/:id",C.UserController.Update)
	app.Delete("/users/:id",C.UserController.Delete)
	app.Get("/users/:id",C.UserController.FindById)
	app.Get("/users",C.UserController.FindAll)
	app.Post("/alumni",C.AlumniController.Create)
	app.Put("/alumni/:id",C.AlumniController.Update)
	app.Delete("/alumni/:id",C.AlumniController.Delete)
	app.Get("/alumni/:id",C.AlumniController.FindById)
	app.Get("/alumni",C.AlumniController.FindAll)
	app.Post("/pekerjaan",C.PekerjaanAlumniController.Create)
	app.Put("/pekerjaan/:id",C.PekerjaanAlumniController.Update)
	app.Delete("/pekerjaan/:id",C.PekerjaanAlumniController.Delete)
	app.Get("/pekerjaan/:id",C.PekerjaanAlumniController.FindById)
	app.Get("/pekerjaan",C.PekerjaanAlumniController.FindAll)

	return app
}