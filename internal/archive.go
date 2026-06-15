package internal

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

func CreateArchive(config *Config) (string, error) {

	name := fmt.Sprintf("backup-%s.tar.gz",
		time.Now().Format("20060102-150405"))

	out, err := os.Create(name)
	if err != nil {
		return "", err
	}
	defer out.Close()

	gzipWriter:= gzip.NewWriter(out)
	defer gzipWriter.Close()

	tarWriter := tar.NewWriter(gzipWriter)
	defer tarWriter.Close()

	for _, dir := range config.Backup.Directories {
		filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}

			header, err := tar.FileInfoHeader(info, "")
			if err != nil {
				return nil
			}

			header.Name = path

			if err := tarWriter.WriteHeader(header); err != nil {
				return nil
			}

			if !info.IsDir() {
				file, err := os.Open(path)
				if err == nil {
					io.Copy(tarWriter, file)
					file.Close()
				}
			}

			return nil
		})
	}

	return name, nil
}