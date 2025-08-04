package main

import (
	"log"
	"os"

	"request/models"

	"github.com/gofiber/fiber/v2"
	"github.com/oarkflow/jsonschema"
	"github.com/oarkflow/jsonschema/request"
)

func schemaValidator(file string) fiber.Handler {
	sampleSchema, _ := os.ReadFile(file)
	compiler := jsonschema.NewCompiler()
	schema, err := compiler.Compile(sampleSchema)
	return func(ctx *fiber.Ctx) error {
		if err != nil {
			return err
		}
		var p models.Person

		err := request.UnmarshalFiberCtx(schema, ctx, &p)
		if err != nil {
			return err
		}
		ctx.Locals("person", p)
		return ctx.Next()
	}
}

func main() {
	app := fiber.New()
	app.Post("/", schemaValidator("schema_request.json"), func(c *fiber.Ctx) error {
		person := c.Locals("person").(models.Person)
		return c.JSON(person)
	})
	log.Fatal(app.Listen(":3000"))
}
