package main

import (
	"os"
	"path/filepath"
)

func FolderWipe(directory string) error {
	crashReports, err := os.ReadDir(directory)
	if err != nil {
		return err
	}

	for _, crashReports := range crashReports {
		crPath := filepath.Join(directory, crashReports.Name())
		err = os.RemoveAll(crPath)
		if err != nil {
			return nil
		}
	}
	return nil
}
