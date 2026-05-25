package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	commands "github.com/matthewmoodley048/gator/internal/commands"
	config "github.com/matthewmoodley048/gator/internal/config"
	"github.com/matthewmoodley048/gator/internal/database"
)

func main() {
	currentCfg := config.ReadConfig()
	state := commands.State{}
	state.Cfg = &currentCfg
	db, err := sql.Open("postgres", state.Cfg.URL)
	if err != nil {
		log.Fatalf("Error while connecting to db: %s", err)
	}

	dbQueries := database.New(db)
	state.DB = dbQueries
	var cmds commands.Commands

	cmds.Cmds = map[string]func(*commands.State, commands.Command) error{}

	cmds.Register("login", commands.HandlerLogin)
	cmds.Register("register", commands.HandlerRegister)
	cmds.Register("reset", commands.HandlerReset)

	cmds.Register("users", commands.HandlerGetUsers)
	cmds.Register("agg", commands.HandlerAgg)

	cmds.Register("addfeed", commands.MiddlewareLoggedIn(commands.HandlerAddFeed))
	cmds.Register("feeds", commands.HandlerFetchAllFeeds)
	cmds.Register("unfollow", commands.MiddlewareLoggedIn(commands.HandlerUnFollow))
	cmds.Register("follow", commands.MiddlewareLoggedIn(commands.HandlerFollow))
	cmds.Register("following", commands.MiddlewareLoggedIn(commands.HandlerFollowing))
	cmds.Register("scrapeFeeds", commands.HandlerScrapeFeeds)
	cmds.Register("browse", commands.HandlerBrowse)
	args := os.Args

	if len(args) < 2 {
		log.Fatalf("to run a command, you need to pass the name and the argument/s. ")
	}

	cmdName := args[1]
	cmdArgs := args[2:]
	var command commands.Command
	command.Name = cmdName
	command.Args = cmdArgs
	err = cmds.Run(&state, command)
	if err != nil {
		log.Fatalf("Error while running command: %s", err)
	}
}
