package internal

import (
	"sort"

	"github.com/pkg/sftp"
)

func ApplyRotation(client *SSHClient, cfg *Config) error {

	sftpClient, err := sftp.NewClient(client.Client)
	if err != nil {
		return err
	}
	defer sftpClient.Close()

	files, err := sftpClient.ReadDir(cfg.BackupServer.RemotePath)
	if err != nil {
		return err
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].ModTime().Before(files[j].ModTime())
	})

	if len(files) <= cfg.Backup.KeepLast {
		return nil
	}

	toDelete := files[:len(files)-cfg.Backup.KeepLast]

	for _, f := range toDelete {
		sftpClient.Remove(cfg.BackupServer.RemotePath + "/" + f.Name())
	}

	return nil
}