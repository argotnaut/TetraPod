package core

import (
	"bytes"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"pod/pod/core/models"

	toml "github.com/pelletier/go-toml"
	"github.com/spf13/viper"
)

const (
	ROOT_PATH             = ".pod"
	CURRENT_DEFAULTS_PATH = "current_defaults.toml"
	DEFAULTS_PATH         = "saved_defaults.toml"
	DATABASE_FILE         = "podcast_database.db"
)

type ConfigHandler struct {
	CurrentDefs          CurrentDefaults
	Aliases              map[string]string
	currentDefaultsViper *viper.Viper
	aliasesViper         *viper.Viper
}

func GetRootPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("Error getting home directory: %v\n", err)
		return "", err
	}
	return filepath.Join(homeDir, ROOT_PATH), nil
}

func currentDefaultsViper(rootPath string) *viper.Viper {
	currentDefaults := viper.New()
	currentDefaultsPath := filepath.Join(rootPath, CURRENT_DEFAULTS_PATH)

	currentDefaults.SetConfigFile(currentDefaultsPath)
	currentDefaults.SetDefault("defaults", GetDefaultCurrentDefaults())

	return currentDefaults
}

func savedDefaultsViper(rootPath string) *viper.Viper {
	savedDefaults := viper.New()
	savedDefaultsPath := filepath.Join(rootPath, DEFAULTS_PATH)

	savedDefaults.SetConfigFile(savedDefaultsPath)

	return savedDefaults
}

func (h *ConfigHandler) readCurrentDefaults(rootPath string) error {
	config := currentDefaultsViper(rootPath)
	h.currentDefaultsViper = config
	currentDefaultsPath := filepath.Join(rootPath, CURRENT_DEFAULTS_PATH)

	if err := config.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			viper.WriteConfigAs(currentDefaultsPath)
			return fmt.Errorf("Error reading config file: %v\n", err)
		} else {
			config.WriteConfigAs(currentDefaultsPath)
		}
	}

	if err := config.UnmarshalKey("defaults", &h.CurrentDefs); err != nil {
		return fmt.Errorf("Error reading config: %v\n", err)
	}

	return nil
}

func (h *ConfigHandler) ReadConfigFiles() error {
	rootPath, err := GetRootPath()
	if err != nil {
		return err
	}

	err = h.readCurrentDefaults(rootPath)
	if err != nil {
		return err
	}

	return nil
}

func (h *ConfigHandler) WriteCurrentDefaults() error {
	h.currentDefaultsViper.Set("defaults", h.CurrentDefs)

	return h.currentDefaultsViper.WriteConfig()
}

func (h *ConfigHandler) WriteAlias(key string, value string) error {
	h.aliasesViper.Set(key, value)

	return h.aliasesViper.WriteConfig()
}

func (h *ConfigHandler) ReadAlias(key string) (string, error) {
	if value, ok := h.Aliases[key]; ok {
		return value, nil
	}

	return "", fmt.Errorf("Alias %s not found\n", key)
}

func (h *ConfigHandler) DeleteAlias(key string) error {
	configMap := h.aliasesViper.AllSettings()

	if _, ok := configMap[key]; !ok {
		return fmt.Errorf("Key '%s' not found\n", key)
	}

	delete(configMap, key)
	encodedConfig, _ := toml.Marshal(configMap)
	err := h.aliasesViper.ReadConfig(bytes.NewReader(encodedConfig))
	if err != nil {
		return err
	}
	return h.aliasesViper.WriteConfig()
}

func (h *ConfigHandler) GetDatabaseFile() (string, error) {
	rootPath, err := GetRootPath()
	dbPath := filepath.Join(rootPath, DATABASE_FILE)
	if err != nil {
		return "", fmt.Errorf("error getting the root path: %+v", err)
	}
	return dbPath, nil
}

func (h *ConfigHandler) initDBFile() error {
	dbFile, err := h.GetDatabaseFile()
	if err != nil {
		return fmt.Errorf("error getting the DB file path: %+v", err)
	}
	_, err = os.Stat(dbFile)
	if os.IsNotExist(err) {
		_, err := os.Create(dbFile)
		if err != nil {
			return fmt.Errorf("error creating the DB file: %+v", err)
		}
		sqliteDatabase, err := sql.Open("sqlite", dbFile)
		if err != nil {
			return fmt.Errorf("there was an error trying to open the database file: %+v", err.Error())
		}
		defer sqliteDatabase.Close()
		err = models.CreatePodcastTables(sqliteDatabase)
		if err != nil {
			return fmt.Errorf("there was an error creating the podcast tables: %+v", err.Error())
		}
		err = models.CreateEpisodeTables(sqliteDatabase)
		if err != nil {
			return fmt.Errorf("there was an error creating the episode tables: %+v", err.Error())
		}
	}

	return nil
}

func (h *ConfigHandler) Init() (*ConfigHandler, error) {
	err := h.ReadConfigFiles()
	if err != nil {
		return nil, err
	}
	err = h.initDBFile()
	if err != nil {
		return nil, err
	}
	return h, nil
}
