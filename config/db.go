package config

type DbConfig struct {
	DbUsername string
	DbPassword string
	DbName     string
	DbHost     string
	DbPort     string
}

func NewDbConfig() *DbConfig {
	InitEnv()
	return &DbConfig{
		DbUsername: GetEnv("DBUSERNAME", "root"),
		DbPassword: GetEnv("DBPASSWORD", "1234"),
		DbName:     GetEnv("DBNAME", "GrimGaurd"),
		DbHost:     GetEnv("DBHOST", "localhost"),
		DbPort:     GetEnv("DBPORT", "5432"),
	}
}
