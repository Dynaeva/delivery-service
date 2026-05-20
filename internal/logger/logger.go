package logger

import "go.uber.org/zap"

// глобальный logger
var Log *zap.SugaredLogger

// запуск logger
func InitLogger() {

	// создаем logger
	logger, _ := zap.NewProduction()

	// sugar logger
	Log = logger.Sugar()
}
