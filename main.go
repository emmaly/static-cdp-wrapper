package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	chromePath := `C:\Program Files\Google\Chrome Beta\Application\chrome.exe`
	args := append(os.Args[1:], "--remote-debugging-port=9234")
	cmd := exec.Command(chromePath, args...)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error running Chrome: %v\n", err)
		os.Exit(1)
	}
}
