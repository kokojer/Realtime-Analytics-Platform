package readinesshttp

type ProbeStatus struct {
	Service string `json:"service" enum:"ingest" example:"ingest" doc:"Имя сервиса."`
	Status  string `json:"status" enum:"ok,ready" example:"ready" doc:"Статус проверки."`
}

type ProbeStatusOutput struct {
	Body ProbeStatus
}
