package validation

import (
	"github.com/go-playground/validator/v10"

	"go-clean-api-boilerplate/common"
)

func PhoneNumberValidator(fld validator.FieldLevel) bool {

	value, ok := fld.Field().Interface().(string)
	if !ok {
		return false
	}

	return common.PhoneNumberValidate(value)
}
