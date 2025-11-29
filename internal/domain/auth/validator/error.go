package validators

import (
	"github.com/go-playground/validator/v10"
)

func TranslateValidationErrors(err error) string {
	if errs, ok := err.(validator.ValidationErrors); ok {
		for _, e := range errs {

			field := e.Field()
			tag := e.Tag()

			if fieldMsg, exists := FieldMessages[field]; exists {
				if msg, ok := fieldMsg[tag]; ok {
					return msg // return the first error
				}
			}

			// fallback message

		}
	}
	return "Invalid request"
}
