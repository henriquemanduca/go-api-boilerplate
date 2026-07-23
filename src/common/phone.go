package common

import (
	"log"
	"regexp"
)

// Generic E.164-ish phone pattern: optional leading +, 8 to 15 digits.
// Replace with your country/region specific pattern if needed.
const phoneNumberPattern string = `^\+?[0-9]{8,15}$`

func PhoneNumberValidate(phoneNumber string) bool {
	res, err := regexp.MatchString(phoneNumberPattern, phoneNumber)
	if err != nil {
		log.Print(err.Error())
	}
	return res
}
