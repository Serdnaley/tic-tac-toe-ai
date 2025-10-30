package main

import (
	"tictactoe/internal/game"
	"tictactoe/internal/map_builder"
)

func main() {
	builder := map_builder.NewMapBuilder()

	g, err := game.NewGame(7, 3)
	if err != nil {
		panic(err)
	}

	err = builder.BuildWinMap(g)
	if err != nil {
		panic(err)
	}

	wait := make(chan struct{})
	<-wait
}
