package apihttp

type ErrorResponse struct {
	Error ErrorBody `json:"error" doc:"Описание ошибки запроса."`
}

type ErrorBody struct {
	Code    string `json:"code" example:"invalid_request" doc:"Машинный код ошибки."`
	Message string `json:"message" example:"Некорректный запрос." doc:"Человекочитаемое описание ошибки."`
}
