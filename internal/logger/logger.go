package logger

import (
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func SetGlobalLevel(level string) error {
	zerologLevel, err := zerolog.ParseLevel(level)
	if err != nil {
		return err
	}
	zerolog.SetGlobalLevel(zerologLevel)
	zerolog.DefaultContextLogger = &log.Logger
	log.Info().Str("level", level).Msg("Log level set")
	return nil
}
