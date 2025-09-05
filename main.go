package main

import (
    "log"
    "ArthaFreestyle/go-fiber/injector"
    "ArthaFreestyle/go-fiber/app"

)

func main() {

    AppController := injector.InitializedService()

    app := app.NewRouter(*AppController)

    log.Fatal(app.Listen(":3000"))
}