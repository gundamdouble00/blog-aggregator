package main

type command struct {
	name string
	args []string
}

type commands struct {
	cmds map[string]func(*state, command) error
	// aggCmd map[string]func(context.Context, string) (*RSSFeed, error)
}
