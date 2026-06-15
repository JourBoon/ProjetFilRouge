package internal

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pkg/sftp"
)

func Restore(client *SSHClient, cfg *Config, file string) error {

	sftpClient, err := sftp.NewClient(client.Client)
	if err != nil {
		return err
	}
	defer sftpClient.Close()

	backupRemote := filepath.Join(cfg.BackupServer.RemotePath, file)

	src, err := sftpClient.Open(backupRemote)
	if err != nil {
		return err
	}
	defer src.Close()

	local := "/tmp/" + file
	dst, err := os.Create(local)
	if err != nil {
		return err
	}
	defer dst.Close()

	dst.ReadFrom(src)

	fmt.Println("Downloaded to:", local)

	return nil
}