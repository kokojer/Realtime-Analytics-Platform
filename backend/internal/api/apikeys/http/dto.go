package apikeyshttp

import "realtime-analytics-platform/backend/internal/domain"

type ListAPIKeysInput struct {
	Limit  int `query:"limit" minimum:"1" maximum:"100" default:"25" doc:"Количество записей."`
	Offset int `query:"offset" minimum:"0" maximum:"2147483647" default:"0" doc:"Смещение страницы."`
}

type ListAPIKeysOutput struct {
	Body ListAPIKeysResponse
}

type ListAPIKeysResponse struct {
	Items  []domain.APIKey `json:"items" doc:"API-ключи на текущей странице."`
	Limit  int             `json:"limit" minimum:"1" maximum:"100" example:"25" doc:"Фактически примененный размер страницы."`
	Offset int             `json:"offset" minimum:"0" example:"0" doc:"Фактически примененное смещение."`
	Total  int             `json:"total" minimum:"0" example:"132" doc:"Общее количество активных API-ключей."`
}

type CreateAPIKeyInput struct {
	Body struct {
		Name   string `json:"name" minLength:"1" maxLength:"255" pattern:".*\\S.*" doc:"Название ключа. Не может состоять только из пробелов."`
		Secret string `json:"secret" minLength:"1" maxLength:"4096" doc:"Секретная строка для создания ключа."`
	}
}

type CreateAPIKeyOutput struct {
	Status int `header:":status"`
	Body   CreateAPIKeyResponse
}

type CreateAPIKeyResponse struct {
	APIKey  domain.APIKey `json:"api_key" doc:"Созданный API-ключ без секретной части."`
	FullKey string        `json:"full_key" minLength:"1" example:"rap_YWJjZGVmZ2hp_QA4qkTXj9yN9CEjKdr0t3B4lm4f0hH6yxgVSCYdN3eo" doc:"Полный API-ключ. Возвращается только один раз при создании."`
}

type DeleteAPIKeyInput struct {
	ID   string `path:"id" format:"uuid" doc:"ID API-ключа в формате UUID."`
	Body struct {
		Secret string `json:"secret" minLength:"1" maxLength:"4096" doc:"Секретная строка для удаления ключа."`
	}
}

type DeleteAPIKeyOutput struct {
	Status int `header:":status"`
}
