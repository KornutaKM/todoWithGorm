package configs


type Configs struct {
	Db DbConfig
}

type DbConfig struct {
	Dsn string
}

