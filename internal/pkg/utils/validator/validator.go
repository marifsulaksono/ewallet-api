package validator

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
)

/*
	this validator is for validating request body

	how to use it
	1. import validator
	2. use validator.NewValidator()

		more info contact me @marifsulaksono
*/

type CustomValidator struct {
	Validator *validator.Validate
}

func NewValidator() *validator.Validate {
	v := validator.New()

	// Register custom type for decimal.Decimal to support numeric validation tags (gt, gte, lt, lte)
	v.RegisterCustomTypeFunc(func(field reflect.Value) interface{} {
		if val, ok := field.Interface().(decimal.Decimal); ok {
			f, _ := val.Float64()
			return f
		}
		return nil
	}, decimal.Decimal{})

	return v
}

func (cv *CustomValidator) Validate(i interface{}) error {
	err := cv.Validator.Struct(i)
	if err != nil {
		var errorMessages []string
		for _, e := range err.(validator.ValidationErrors) {
			errorMessage := fmt.Sprintf("Invalid Field: '%s', Condition: '%s'", e.Field(), e.ActualTag())
			if e.Param() != "" {
				errorMessage += fmt.Sprintf("=%s", e.Param())
			}
			errorMessages = append(errorMessages, errorMessage)
		}
		return errors.New(strings.Join(errorMessages, " | "))
	}
	return nil
}
