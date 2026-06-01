package domain

import "time"

type APIKey struct {
	ID        string    `json:"id" format:"uuid" example:"550e8400-e29b-41d4-a716-446655440000" doc:"ID API-ключа."`
	Name      string    `json:"name" minLength:"1" maxLength:"255" example:"Production ingest key" doc:"Название API-ключа."`
	Prefix    string    `json:"prefix" minLength:"1" example:"rap_YWJjZGVmZ2hp" doc:"Публичный префикс API-ключа. Полный ключ по нему не восстанавливается."`
	CreatedAt time.Time `json:"created_at" example:"2026-05-26T10:30:00Z" doc:"Дата и время создания API-ключа."`
}
