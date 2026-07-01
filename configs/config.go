package configs

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Conf struct {
	Db   DbConf
	Auth AuthConf
}

type DbConf struct {
	Dsn string
}

type AuthConf struct {
	Secret string
}

func LoadConf() *Conf {
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file")
	}
	return &Conf{
		Db: DbConf{
			Dsn: os.Getenv("DSN"),
		},
		Auth: AuthConf{
			Secret: os.Getenv("TOKEN"),
		},
	}
}
