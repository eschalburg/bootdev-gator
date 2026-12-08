package main

import "fmt"

type command struct {
	name string
	args []string
}

type commands struct {
	cmds 			 []command
	handlerMap map[string]func(*state, command) error
}
var cmds = &commands{
	cmds:       []command{},
	handlerMap: make(map[string]func(*state, command) error),
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.handlerMap[name] = f
}

func (c *commands) run(s *state, cmd command) error {
	if handler, ok := c.handlerMap[cmd.name]; ok {
		return handler(s, cmd)
	} else {
		fmt.Printf("Error running command %s: %v\n", cmd.name, ok)
		return fmt.Errorf("Error running command %s: %v", cmd.name, ok)
	}
}

func registerCommands() {
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerList)
	cmds.register("agg", handlerFeed)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerGetFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))
}