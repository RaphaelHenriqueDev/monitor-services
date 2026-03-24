package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	Interval int      `json:"interval"`
	URLs	 []string `json:"urls"`
}

func Load(path string) (Config, error) {
	var cfg Config

	file, err := os.Open(path)
	if err != nil {
		return cfg, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&cfg)
	return cfg, err
}