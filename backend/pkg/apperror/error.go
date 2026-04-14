package apperror

type AppError struct {
	Status  string `json:"status"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return e.Message
}

func New(pcode string, pmsg string) *AppError {
	return &AppError{
		Status:  "E",
		Code:    pcode,
		Message: pmsg,
	}
}
