package logger

import "go.uber.org/zap"

func NewProduction() (*zap.Logger, error) {
	return zap.NewProduction()
}

func NewDevelopment() (*zap.Logger, error) {
	return zap.NewDevelopment()
}
