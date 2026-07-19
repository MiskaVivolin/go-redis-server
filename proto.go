package main

type Command struct {
	// Command name, e.g. "SET", "GET", etc.
}

func parseCommand(msg []byte) (Command, error) {
	return Command{}, nil
}