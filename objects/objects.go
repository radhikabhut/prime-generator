package objects

type GenericError struct {
	Status     bool   `json:"status"`
	ErrMsg     string `json:"errMsg"`
	StatusCode int    `json:"-"`
}

func (g *GenericError) Error() string {
	return g.ErrMsg
}

var InternalServerError = GenericError{
	Status:     false,
	ErrMsg:     "internal server error",
	StatusCode: 500,
}

type GenericRes struct {
	Status bool `json:"status"`
}
