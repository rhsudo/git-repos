/*
Copyright © 2024 NAME HERE <EMAIL ADDRESS>

*/
package main

import (
	_ "github.com/roberthamel/git-repos/cmd/apply"
	_ "github.com/roberthamel/git-repos/cmd/clean"
	_ "github.com/roberthamel/git-repos/cmd/status"

	"github.com/roberthamel/git-repos/cmd"
)

func main() {
	cmd.Execute()
}
