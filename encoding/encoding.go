package encoding

import (
	"encoding/json"
	"os"

	"github.com/hive-bootcamp/final-project-encoding-go/models"
	"gopkg.in/yaml.v3"
)

// JSONData тип для перекодирования из JSON в YAML
type JSONData struct {
	DockerCompose *models.DockerCompose
	FileInput     string
	FileOutput    string
}

// YAMLData тип для перекодирования из YAML в JSON
type YAMLData struct {
	DockerCompose *models.DockerCompose
	FileInput     string
	FileOutput    string
}

// MyEncoder интерфейс для структур YAMLData и JSONData
type MyEncoder interface {
	Encoding() error
}

// Encoding перекодирует файл из JSON в YAML
func (j *JSONData) Encoding() error {
	// ниже реализуйте метод
	jeys, err := os.ReadFile(j.FileInput)
	if err != nil {
		return nil
	}
	if err := json.Unmarshal(jeys, &j.DockerCompose); err != nil {
		return nil
	}
	yamling, err := yaml.Marshal(j.DockerCompose)
	if err != nil {
		return nil
	}
	if err := os.WriteFile(j.FileOutput, yamling, 0644); err != nil {
		return nil
	}

	return nil
}

// Encoding перекодирует файл из YAML в JSON
func (y *YAMLData) Encoding() error {
	// Ниже реализуйте метод
	yamling, err := os.ReadFile(y.FileInput)
	if err != nil {
		return nil
	}
	if err := yaml.Unmarshal(yamling, &y.DockerCompose); err != nil {
		return nil
	}
	jeys, err := json.MarshalIndent(y.DockerCompose, "", " ")
	if err != nil {
		return nil
	}
	if err := os.WriteFile(y.FileOutput, jeys, 0644); err != nil {
		return nil
	}
	return nil
}
