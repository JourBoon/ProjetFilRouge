package internal

import (
	"fmt"
	"os"

	"golang.org/x/crypto/ssh"
)

type SSHClient struct {
	Client *ssh.Client
}

func NewSSHClient(cfg *Config) (*SSHClient, error) {

	key, err := os.ReadFile(os.Getenv("HOME") + "/.ssh/id_ed25519")
	if err != nil {
		return nil, err
	}

	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, err
	}

	sshConfig := &ssh.ClientConfig{
		User: cfg.BackupServer.User,
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(signer),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	address := fmt.Sprintf("%s:%d", cfg.BackupServer.Host, cfg.BackupServer.Port)

	client, err := ssh.Dial("tcp", address, sshConfig)
	if err != nil {
		return nil, err
	}

	return &SSHClient{Client: client}, nil
}

func (s *SSHClient) Close() {
	s.Client.Close()
}