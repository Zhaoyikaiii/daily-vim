package main

import (
	"flag"
	"fmt"
	"os"

	"daily-vim/internal/vimmcp"
)

func main() {
	binary := flag.String("binary", "", "Path to the built Daily Vim executable")
	dir := flag.String("dir", ".daily", "Practice directory used by the trainer")
	flag.Parse()
	if *binary == "" {
		fmt.Fprintln(os.Stderr, "Use make mcp to build and install the project MCP server.")
		os.Exit(1)
	}
	project, err := os.Getwd()
	if err == nil {
		var path string
		path, err = vimmcp.Install(project, *binary, *dir)
		if err == nil {
			fmt.Println("Installed Daily Vim MCP:", path)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
