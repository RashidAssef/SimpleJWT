package database

type HEADER struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

type PAYLOAD struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
