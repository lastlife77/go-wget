// Command go-wget provides a minimal wget-like CLI tool.
// It supports recursive page downloading with configurable depth
// and concurrency.
package main

import "github.com/lastlife77/go-wget/internal/app"

func main() {
	app.Cmd()
}
