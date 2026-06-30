package utils

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"test/pkg/models/errs/net"

	"github.com/go-playground/validator/v10"
)

func ResponseFromValidationError(validationErrs validator.ValidationErrors) net.ErrorResponse {
	var errMsgs []string
	for _, err := range validationErrs {
		//TODO добавить ещё сообщений
		switch err.ActualTag() {
		case "required":
			msg := fmt.Sprintf(
				"Поле \"%s\" является обязательным",
				err.Field(),
			)
			errMsgs = append(errMsgs, msg)
		case "uuid":
			msg := fmt.Sprintf(
				"Поле \"%s\" должно содержать валидный UUID",
				err.Field(),
			)
			errMsgs = append(errMsgs, msg)
		case "uuid4":
			msg := fmt.Sprintf(
				"Поле \"%s\" должно содержать валидный UUID4",
				err.Field(),
			)
			errMsgs = append(errMsgs, msg)
		case "max":
			if err.Kind().String() == "string" {
				msg := fmt.Sprintf(
					"Поле \"%s\" превышает максимально доступную длину (%s)",
					err.Field(),
					err.Param(),
				)
				errMsgs = append(errMsgs, msg)
			} else {
				msg := fmt.Sprintf(
					"Поле \"%s\" превышает максимально доступное значение (%s)",
					err.Field(),
					err.Param(),
				)
				errMsgs = append(errMsgs, msg)
			}
		case "min":
			msg := fmt.Sprintf(
				"Поле \"%s\" меньше минимального доступного значения (%s)",
				err.Field(),
				err.Param(),
			)
			errMsgs = append(errMsgs, msg)
		case "oneof":
			msg := fmt.Sprintf(
				"Поле \"%s\" выходит за рамки разрешённых значений (%s)",
				err.Field(),
				err.Param(),
			)
			errMsgs = append(errMsgs, msg)

		default:
			msg := fmt.Sprintf(
				"Поле \"%s\" не прошло валидацию",
				err.Field(),
			)
			errMsgs = append(errMsgs, msg)
		}
	}
	return net.FromValidationError(strings.Join(errMsgs, "; "))
}

func Validator() *validator.Validate {
	v := validator.New()
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
	return v
}

func ValidateModel(model interface{}) *net.ErrorResponse {
	err := Validator().Struct(model)
	var response net.ErrorResponse
	if err != nil {
		var validateErr validator.ValidationErrors
		isValidationErrors := errors.As(err, &validateErr)
		if isValidationErrors {
			response = ResponseFromValidationError(validateErr)
		} else {
			response = ResponseFromError(err)
		}
		return &response
	}
	return nil
}
