package cmdutil

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
)

func WriteDetailsToFile(data []byte, outPath string) error {
	err := os.MkdirAll(filepath.Dir(outPath), os.ModePerm)
	if err != nil {
		return err
	}

	// Exports hold account data (editors' emails, domains, IDs), so a new
	// file is readable by its owner only. An existing file keeps its mode.
	err = os.WriteFile(outPath, data, 0o600)
	if err != nil {
		return err
	}
	return nil
}

func UnmarshallJsonFromReader(file io.Reader, object interface{}) error {
	jsonFile, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	err = json.Unmarshal(jsonFile, &object)
	if err != nil {
		return err
	}
	return nil
}
