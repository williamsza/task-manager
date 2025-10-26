package config

import "time"

// AppConfig contém as configurações globais da aplicação
type AppConfig struct {
	Server   ServerConfig
	Business BusinessConfig
}

// ServerConfig contém configurações do servidor HTTP
type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// BusinessConfig contém regras de negócio configuráveis
type BusinessConfig struct {
	MinTitleLength        int
	MaxTitleLength        int
	MaxDescriptionLength  int
	MinDeadlineFromNow    time.Duration
	NotificationThreshold time.Duration
}

// DefaultConfig retorna uma configuração padrão
func DefaultConfig() AppConfig {
	return AppConfig{
		Server: ServerConfig{
			Port:         ":8080",
			ReadTimeout:  time.Second * 15,
			WriteTimeout: time.Second * 15,
		},
		Business: BusinessConfig{
			MinTitleLength:        3,
			MaxTitleLength:        100,
			MaxDescriptionLength:  500,
			MinDeadlineFromNow:    time.Hour,      // mínimo 1 hora no futuro
			NotificationThreshold: time.Hour * 24, // notifica 24h antes
		},
	}
}
