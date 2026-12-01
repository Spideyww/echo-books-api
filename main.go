package main

import (
	"log"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"go-echo-library/handlers"
)

func main() {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	store := handlers.NewBookStore()

	e.GET("/books", store.GetBooks)
	e.POST("/books", store.CreateBook)
	e.GET("/books/:id", store.GetBook)
	e.PUT("/books/:id", store.UpdateBook)
	e.DELETE("/books/:id", store.DeleteBook)

	log.Fatal(e.Start(":3333"))
}
