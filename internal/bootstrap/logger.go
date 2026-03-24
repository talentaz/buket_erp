package bootstrap

import (
	log "github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/config"
)

func InitLogger(cfg *config.Config) {
	log.SetFormatter(&log.JSONFormatter{})

	lvl, _ := log.ParseLevel(cfg.LogLevel)
	log.SetLevel(lvl)
	log.Infof("log level: %s", lvl.String())
}
