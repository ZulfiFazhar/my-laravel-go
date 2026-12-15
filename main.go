package main

import (
	laravel "go.laravel.com"

	"laravel-go/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
