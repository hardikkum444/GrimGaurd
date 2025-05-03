package config

type ServerConfig struct {
	PublicHost string
	Port       string
}

func NewServerConfig() *ServerConfig {
	InitEnv()
	return &ServerConfig{
		PublicHost: GetEnv("PUBLICHOST", "localhost"),
		Port:       GetEnv("PORT", "8081"),
	}
}
