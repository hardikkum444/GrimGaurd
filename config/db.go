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
		DbUsername: GetEnv("DbUsername", "root"),
		DbPassword: GetEnv("DbPassword", "1234"),
		DbName:     GetEnv("DbName", "GrimGaurd"),
		DbHost:     GetEnv("DbHost", "localhost"),
		DbPort:     GetEnv("DbPort", "5432"),
	}
}
