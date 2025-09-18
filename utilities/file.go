package utilities

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
)

type ManifestJSONData struct {
	Command string `json:"command"`
	Name    string `json:"name"`
}

type ManifestData struct {
	Command string
	Name    string
}

func getManifestFullPath(packageName string) string {
	manifestDirectory := "./manifests/"
	fullPath := filepath.Join(manifestDirectory, packageName+".json")

	return fullPath
}

func GetCommandNameFromManifest(name string) string {
	var manifest ManifestData

	manifestFileExists := FileExistsInManifests(name)

	if manifestFileExists {
		var manifestErr error
		manifest, manifestErr = ReadManifestJSONFile(name)

		if manifestErr != nil {
			return ""
		}

		return manifest.Command
	}

	return name
}

func FileExistsInManifests(filename string) bool {
	_, err := os.Stat(getManifestFullPath(filename))

	if os.IsNotExist(err) {
		return false
	}

	return true
}

func ReadManifestJSONFile(packageName string) (ManifestData, error) {
	file, err := os.Open(getManifestFullPath(packageName))

	if err != nil {
		panic(err)
	}

	defer file.Close()

	bytes, err := io.ReadAll(file)

	if err != nil {
		return ManifestData{}, err
	}

	var data ManifestJSONData

	if err := json.Unmarshal(bytes, &data); err != nil {
		return ManifestData{}, err
	}

	return ManifestData{
		Command: data.Command,
		Name:    data.Name,
	}, nil
}
