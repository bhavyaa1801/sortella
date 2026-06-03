package scanner

import (
	"os"
	"path/filepath"
	"sortella/internal/models"
)

func ScanDirectory(path string) ([]models.FileInfo, error) {

	var files []models.FileInfo

	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {

		if entry.IsDir() {
			continue
		}

		fullPath := filepath.Join(path, entry.Name())

		info, err := entry.Info()
		if err != nil {
			continue
		}

		file := models.FileInfo{
			FileName:     entry.Name(),
			Path:         fullPath,
			Extension:    filepath.Ext(entry.Name()),
			Size:         info.Size(),
			Modifiedtime: info.ModTime(),
		}

		files = append(files, file)
	}
    
	return files, nil
}
// files humari puri slice hai file me hum per file ka data leke 
// files me store krke 