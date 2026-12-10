package main

import "github.com/rezect/poker-hub/internal/engine"

func main() {
	hand := engine.GetNewHand(
		10,
		20,
		engine.GetPlayer(1, 1000),
		engine.GetPlayer(2, 1000),
		engine.GetPlayer(3, 1000),
		engine.GetPlayer(4, 1000),
		engine.GetPlayer(5, 1000),
	)

	err := hand.StartHandCLI()
	if err != nil {
		panic(err)
	}
}
