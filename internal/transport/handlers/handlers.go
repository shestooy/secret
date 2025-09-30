package handlers

import (
	"go.uber.org/zap"
	"html/template"
	"secret/internal/repository"
)

type UserHandler struct {
	Tmpl    *template.Template
	Logger  *zap.SugaredLogger
	Storage repository.Repository
}
