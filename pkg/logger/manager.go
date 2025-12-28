package logger

// Logger is an interface for logging.
type Logger interface {
	InitLogger(name string)
	Debug(args ...interface{})
	Info(args ...interface{})
	Warn(args ...interface{})
	Error(args ...interface{})
	Fatal(args ...interface{})
}
