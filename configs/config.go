package configs

import (
	"encoding/json"
	"log"
	"os"
)

type Config struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Address  string `json:"address"`
}

func LoadConfig() *Config {
	data, err := os.ReadFile("data.json")
	if err != nil {
		log.Panicln((err.Error()))
	}
	// bytes, err := io.ReadAll(file)
	// if err != nil {
	// 	log.Panicln((err.Error()))
	// }
	newConfig := &Config{}
	json.Unmarshal(data, newConfig)
	return newConfig
}
