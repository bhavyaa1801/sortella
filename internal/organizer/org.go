package organizer

import (
	"os"
	"path/filepath"
	"sortella/internal/models"
)

func OrganizeFiles(files []models.FileInfo, rootPath string) error {

	for _, file := range files {

		categoryFolder := filepath.Join(
			rootPath,
			file.Category,
		)

		err := os.MkdirAll(
			categoryFolder,
			os.ModePerm,
		)

		if err != nil {
			return err
		}

		destinationPath := filepath.Join(
			categoryFolder,
			file.FileName,
		)

		err = os.Rename(
			file.Path,
			destinationPath,
		)

		if err != nil {
			return err
		}
	}

	return nil
}
