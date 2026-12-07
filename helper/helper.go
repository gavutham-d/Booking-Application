package helper

import "strings"

func ValidateUserInput(firstName string, lastName string, email string, userTicket uint, remainTickets uint) (bool, bool, bool) {
	isValidName := len(firstName) >= 2 && len(lastName) >= 2
	isValidEmail := strings.Contains(email, "@")
	isValidTicket := remainTickets >= userTicket && userTicket > 0
	return isValidName, isValidEmail, isValidTicket
}
