package main

import (
	"log"

	"github.com/j3arch/gator/internal/config"
)

type state struct {
	cfg *config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	programState := &state{
		cfg: &cfg,
	}

	cmd := commands{
		registeredCommands: make(map[string]func(*state, command) error),
	}
}
