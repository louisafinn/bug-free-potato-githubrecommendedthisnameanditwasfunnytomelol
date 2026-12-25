package appendJSON

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
)

type LabelData struct {
	FileName string
	FilePath string
}

func AppendToLabelFile(data LabelData, path string) any {
	file, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	var items []LabelData
	if len(file) > 0 {
		if err := json.Unmarshal(file, &items); err != nil {
			return err
		}
	}

	exists := slices.ContainsFunc(items, func(item LabelData) bool {
		return item.FilePath == data.FilePath
	})
	if exists {
		return 0
	}
	items = append(items, data)

	bytesToWrite, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, bytesToWrite, 0o644)
}

func RemoveLabelFromFile(filePath string, path string) error {
	file, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var items []LabelData
	if len(file) > 0 {
		if err := json.Unmarshal(file, &items); err != nil {
			return err
		}
	}

	items = slices.DeleteFunc(items, func(item LabelData) bool {
		return item.FilePath == filePath // true means remove
	})

	bytesToWrite, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, bytesToWrite, 0o644)
}


func RemoveFromLabelFile(filePath string, path string) (bool, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}

	var items []LabelData
	if len(file) > 0 {
		if err := json.Unmarshal(file, &items); err != nil {
			return false, err
		}
	}

	before := len(items)
	items = slices.DeleteFunc(items, func(item LabelData) bool {
		return item.FilePath == filePath
	})
	if len(items) == before {
		return false, nil
	}

	bytesToWrite, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return false, err
	}
	return true, os.WriteFile(path, bytesToWrite, 0o644)
}
