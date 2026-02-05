package services

import "github.com/yourusername/myapp/internal/models"

// Authenticate validates an email+password pair.
func Authenticate(email, password string) (models.User, bool) {
	for _, u := range models.Users {
		if u.Email == email && u.Password == password {
			return u, true
		}
	}
	return models.User{}, false
}
