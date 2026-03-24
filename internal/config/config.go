package config

type Config struct {
	LogLevel string `env:"LOG_LEVEL" envDefault:"info"`
	BindAddr string `env:"BIND_ADDR" envDefault:":89"`
	AppKey   string `env:"APP_KEY" envDefault:"asdf234243sFADGDSFTEWRW321qa"`
	// PgDSN    string `env:"PG_DSN" envDefault:"postgres://db:db@localhost:5449/db?sslmode=disable"`
	PgDSN string `env:"PG_DSN" envDefault:"postgres://postgres:postgres@localhost:5432/db?sslmode=disable"`
}
