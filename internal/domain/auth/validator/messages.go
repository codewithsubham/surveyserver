package validators

var FieldMessages = map[string]map[string]string{
	"Email": {
		"required": "email is required",
		"email":    "email format is invalid",
	},
	"Password": {
		"required": "password is required",
		"min":      "password must be at least 6 characters",
	},
	"Role": {
		"required": "role is required",
		"oneof":    "role must be one of the following: admin, superadmin, panalist, client",
	},
}
