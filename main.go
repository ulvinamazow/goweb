package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/google/uuid"
)

var validate = validator.New()

type ErrorResponse struct {
	Status      int32                 `json:"status"`
	ErrorDetail []ErrorResponseDetail `json:"errorDetail"`
}

type ErrorResponseDetail struct {
	FieldName   string `json:"fieldName"`
	Description string `json:"description"`
}

type UserCreateRequests struct {
	FirstName string `json:"firstName" validate:"required,min=2"`
	LastName  string `json:"lastName" validate:"required"`
	Email     string `json:"email" validate:"required"`
	Password  string `json:"password" validate:"required,min=8,max=16"`
	Age       int32  `json:"age" validate:"required,acceptAge"`
}

type CustomValidationError struct {
	HasError bool
	Field    string
	Tag      string
	Param    string
	Value    interface{}
}

func Validate(data interface{}) []CustomValidationError {
	var customValidationError []CustomValidationError

	if errors := validate.Struct(data); errors != nil {
		for _, fieldError := range errors.(validator.ValidationErrors) {
			var cve CustomValidationError
			cve.HasError = true
			cve.Field = fieldError.Field()
			cve.Tag = fieldError.Tag()
			cve.Param = fieldError.Param()
			cve.Value = fieldError.Value()
			customValidationError = append(customValidationError, cve)
		}
	}
	return customValidationError
}

func main() {
	// middleware
	app := fiber.New()

	validate.RegisterValidation("acceptAge", func(fl validator.FieldLevel) bool {
		return fl.Field().Int() >= 18
	})

	/*
		validationErrorDesctiptionMap := make[string]string{
			"required": "That field should be not null",
			"min": "Your value should be greater than",
			"max": "Your value should be less than"
		}
	*/

	app.Use(recover.New())

	app.Use(func(c *fiber.Ctx) error {
		fmt.Printf("Hello client, you're call my %s%s AND method %s\n", c.BaseURL(), c.Request().RequestURI(), c.Request().Header.Method())
		return c.Next()
	})

	app.Use("/user", func(c *fiber.Ctx) error {
		correlationId := c.Get("X-CorrelationId")
		if correlationId == "" {
			return c.Status(http.StatusBadRequest).JSON("You have to send CorrelationId")
		}

		_, err := uuid.Parse(correlationId)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON("CorrelationId is must be guid")
		}

		c.Locals("correlationId", correlationId)
		return c.Next()

	})

	app.Get("/", func(c *fiber.Ctx) error {
		fmt.Println("Salamlar")
		c.Status(200)
		return c.SendString("hello my first get endpoint")
	})

	app.Get("/user/:userId", func(c *fiber.Ctx) error {
		userIdParam := c.Params("userId")
		fmt.Printf("your userID -> %s\n", userIdParam)
		return c.SendString(fmt.Sprintf("your userID -> %s", userIdParam))
	})

	app.Post("/user", func(c *fiber.Ctx) error {
		fmt.Println("hello my first post endpoint")
		var request UserCreateRequests

		err := c.BodyParser(&request)

		if err != nil {
			fmt.Printf("There Was An Error While Binding Json - ERROR: %v", err.Error())
			return err
		}

		if validationErrors := Validate(request); len(validationErrors) > 0 {
			var errorResponse ErrorResponse
			var errorDetailList []ErrorResponseDetail
			for _, err := range validationErrors {
				var errorDetail ErrorResponseDetail
				errorDetail.FieldName = err.Field
				errorDetail.Description = fmt.Sprintf("%s field has an error, because of that tag: %s", err.Field, err.Tag)
				errorDetailList = append(errorDetailList, errorDetail)
			}
			errorResponse.Status = http.StatusBadRequest
			errorResponse.ErrorDetail = errorDetailList

			return c.Status(http.StatusBadRequest).JSON(errorResponse)
		}

		responseMessage := fmt.Sprintf("%s created successfuly", request.FirstName)
		return c.Status(http.StatusOK).JSON(responseMessage)
	})

	log.Fatal(app.Listen(":3535"))

	// validations

}
