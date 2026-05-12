package internal

import (
	"encoding/json"
	"errors"
	"log"
	"os"
)

type Config struct {
	UserName string `json:"current_user_name"`
	URL      string `json:"db_url"`
}

func ReadConfig() Config {
	config := Config{}

	configPath, err := getJSONPath()
	if err != nil {
		log.Fatal("Error fetching file path: ", err)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		log.Fatal("Error fetching file: ", err)
	}

	err = json.Unmarshal(data, &config)
	if err != nil {
		log.Fatal("Error during Unmarshal(): ", err)
	}

	return config
}

func UpdateName(name string) error {
	if name == "" {
		return errors.New("name cannot be empty")
	}
	config := ReadConfig()

	config.UserName = name

	err := UpdateConfig(config)
	if err == nil {
		return err
	}

	return nil
}

func UpdateConfig(cfg Config) error {
	if cfg.UserName == "" {
		return errors.New("user name cannot be empty")
	}

	if cfg.URL == "" {
		return errors.New("url path cannot be empty")
	}

	configPath, err := getJSONPath()
	if err != nil {
		log.Fatal("Error fetching file path: ", err)
	}

	jsonData, err := json.Marshal(cfg)
	if err != nil {
		log.Fatal(err)
	}

	err = os.WriteFile(configPath, jsonData, 0o600)
	if err != nil {
		return err
	}
	return nil
}

func getJSONPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	configFileName := "/.gatorconfig.json"
	return homeDir + configFileName, nil
}
