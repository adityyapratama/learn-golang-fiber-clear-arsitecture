package controller

type AppController struct {
    UserController            UserController
    AlumniController          AlumniController
    PekerjaanAlumniController PekerjaanAlumniController
}

func NewAppController(
    user UserController,
    alumni AlumniController,
    pekerjaan PekerjaanAlumniController,
) *AppController {
    return &AppController{
        UserController: user,
        AlumniController: alumni,
        PekerjaanAlumniController: pekerjaan,
    }
}
