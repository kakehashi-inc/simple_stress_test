package utils

import (
	"fmt"
	"os"
)

func CleanDirContents(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return os.MkdirAll(dir, 0755)
		}
		return err
	}

	for _, entry := range entries {
		path := fmt.Sprintf("%s/%s", dir, entry.Name())
		if err := os.RemoveAll(path); err != nil {
			return err
		}
	}
	return nil
}

func RecreateDir(dir string) error {
	return CleanDirContents(dir)
}

func ShuffleStrings(strings []string, rng interface{ Intn(int) int }) {
	for i := len(strings) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		strings[i], strings[j] = strings[j], strings[i]
	}
}
