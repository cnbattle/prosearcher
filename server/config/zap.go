package config

import (
	"strings"

	"go.uber.org/zap/zapcore"
)

// Zap struct for zap logger configuration.
type Zap struct {
	Level         string `mapstructure:"level" json:"level" yaml:"level"`                            // Level of logging
	Prefix        string `mapstructure:"prefix" json:"prefix" yaml:"prefix"`                         // Log prefix
	Format        string `mapstructure:"format" json:"format" yaml:"format"`                         // Output format
	Director      string `mapstructure:"director" json:"director" yaml:"director"`                   // Log directory
	EncodeLevel   string `mapstructure:"encode-level" json:"encode-level" yaml:"encode-level"`       // Encoding level
	StacktraceKey string `mapstructure:"stacktrace-key" json:"stacktrace-key" yaml:"stacktrace-key"` // Stacktrace key

	MaxAge       int  `mapstructure:"max-age" json:"max-age" yaml:"max-age"`                      // Log retention time in days
	ShowLine     bool `mapstructure:"show-line" json:"show-line" yaml:"show-line"`                // Whether to show the line number
	LogInConsole bool `mapstructure:"log-in-console" json:"log-in-console" yaml:"log-in-console"` // Whether to output to console
}

// ZapEncodeLevel returns a zapcore.LevelEncoder based on EncodeLevel.
func (z *Zap) ZapEncodeLevel() zapcore.LevelEncoder {
	switch {
	case z.EncodeLevel == "LowercaseLevelEncoder": // Lowercase encoder (default)
		return zapcore.LowercaseLevelEncoder
	case z.EncodeLevel == "LowercaseColorLevelEncoder": // Lowercase encoder with color
		return zapcore.LowercaseColorLevelEncoder
	case z.EncodeLevel == "CapitalLevelEncoder": // Uppercase encoder
		return zapcore.CapitalLevelEncoder
	case z.EncodeLevel == "CapitalColorLevelEncoder": // Uppercase encoder with color
		return zapcore.CapitalColorLevelEncoder
	default:
		return zapcore.LowercaseLevelEncoder
	}
}

// TransportLevel converts a string to a zapcore.Level.
func (z *Zap) TransportLevel() zapcore.Level {
	z.Level = strings.ToLower(z.Level)
	switch z.Level {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "warn":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	case "dpanic":
		return zapcore.DPanicLevel
	case "panic":
		return zapcore.PanicLevel
	case "fatal":
		return zapcore.FatalLevel
	default:
		return zapcore.DebugLevel
	}
}
