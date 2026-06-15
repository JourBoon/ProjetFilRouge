package main

import (
	"fmt"
	"os"

	"backup-system/internal"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: backup [backup|restore|list] [file]")
		return
	}

	config, err := internal.LoadConfig("config.yaml")
	if err != nil {
		panic(err)
	}

	client, err := internal.NewSSHClient(config)
	if err != nil {
		panic(err)
	}
	defer client.Close()

	cmd := os.Args[1]

	switch cmd {

	case "backup":
		file, err := internal.CreateArchive(config)
		if err != nil {
			panic(err)
		}

		if err := internal.Upload(client, config, file); err != nil {
			panic(err)
		}

		internal.ApplyRotation(client, config)

		fmt.Println("Backup done:", file)

	case "list":
		files, _ := internal.ListBackups(client, config)
		for _, f := range files {
			fmt.Println(f)
		}

	case "restore":
		if len(os.Args) < 3 {
			panic("missing file")
		}

		err := internal.Restore(client, config, os.Args[2])
		if err != nil {
			panic(err)
		}

		fmt.Println("Restore done")
	}
}
