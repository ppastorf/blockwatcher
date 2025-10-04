package config

type ApplicationConfig struct {
	Port      string `json:"port"`
	ConfigDir string `json:"config_dir"`
	LogLevel  string `json:"log_level"`
}

func (ac *ApplicationConfig) FromDefaults() *ApplicationConfig {
	ac = &ApplicationConfig{
		Port:      "8080",
		ConfigDir: "config/nodes",
		LogLevel:  "debug",
	}
	return ac
}
