package internal

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pkg/sftp"
)

func Upload(client *SSHClient, cfg *Config, file string) error {

	sftpClient, err := sftp.NewClient(client.Client)
	if err != nil {
		return err
	}
	defer sftpClient.Close()

	src, err := os.Open(file)
	if err != nil {
		return err
	}
	defer src.Close()

	destinationPath := filepath.Join(cfg.BackupServer.RemotePath, filepath.Base(file))

	dst, err := sftpClient.Create(destinationPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = dst.ReadFrom(src)
	if err != nil {
		return err
	}

	fmt.Println("Uploaded:", destinationPath)
	return nil
}

func ListBackups(client *SSHClient, cfg *Config) ([]string, error) {

	sftpClient, err := sftp.NewClient(client.Client)
	if err != nil {
		return nil, err
	}
	defer sftpClient.Close()

	files, err := sftpClient.ReadDir(cfg.BackupServer.RemotePath)
	if err != nil {
		return nil, err
	}

	var res []string
	for _, f := range files {
		res = append(res, f.Name())
	}

	return res, nil
}