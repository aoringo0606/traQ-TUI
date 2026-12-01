package main

import (
	"context"
	"flag"
	"log"

	tea "charm.land/bubbletea/v2"

	traqapi "traq-tui/internal/traq"
	"traq-tui/internal/tui"
)

func main() {
	username := flag.String("username", "", "traQ username")
	password := flag.String("password", "", "traQ password")
	flag.Parse()
	if *username == "" || *password == "" || flag.NArg() != 0 {
		flag.Usage()
		log.Fatal("specify -username and -password")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	client, err := traqapi.Login(ctx, *username, *password)
	if err != nil {
		log.Fatal(err)
	}
	p := tea.NewProgram(tui.New(ctx, client))

	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
