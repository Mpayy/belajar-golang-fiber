package main

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
)

func main() {
	app := fiber.New(fiber.Config{
		IdleTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 5,
		ReadTimeout:  time.Second * 5,
	})

	// middleware
	// kalau di tambah prefix /api, berarti middleware hanya jalan di url yang ada apinya
	app.Use("/api",func (ctx fiber.Ctx) error {
		fmt.Println("I'm middleware before processing request")
		err := ctx.Next()
		fmt.Println("I'm middleware after processing request")
		return err 
	})

	app.Get("/api/hello", func(c fiber.Ctx) error {
		return c.SendString("Hello World")
	})

	if fiber.IsChild() {
		fmt.Println("I'm child process")
	} else {
		fmt.Println("I'm parent process")
	}

	err := app.Listen("localhost:8080", fiber.ListenConfig{
		EnablePrefork: true,
	})

	if err != nil {
		panic(err)
	}
}
