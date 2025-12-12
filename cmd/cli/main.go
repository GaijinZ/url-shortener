package main

import (
	"fmt"
	"os"

	"url-shortener/internal/cli/commands"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	apiBase := os.Getenv("API_BASE")
	cli := commands.NewCLI(apiBase)

	cmd := os.Args[1]

	switch cmd {

	case "add":
		if len(os.Args) < 3 {
			return
		}
		cli.Add(os.Args[2])

	case "update":
		if len(os.Args) < 4 {
			return
		}
		cli.Update(os.Args[2], os.Args[3])

	case "delete":
		if len(os.Args) < 3 {
			return
		}
		cli.Delete(os.Args[2])

	case "check":
		if len(os.Args) < 3 {
			return
		}
		cli.Check(os.Args[2])

	default:
		fmt.Printf("Unknown command: %s\n", cmd)
		printUsage()
	}
}

func printUsage() {
	fmt.Println("URL Shortener CLI")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  add [url]            - Add new short URL")
	fmt.Println("  check ![short]       - Get original URL")
	fmt.Println("  update [short] [url] - Update short URL")
	fmt.Println("  delete [short]       - Delete short URL")
}
