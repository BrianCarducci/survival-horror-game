package main

import rl "github.com/gen2brain/raylib-go/raylib"

func main() {
	rl.InitWindow(800, 600, "Briar's Nightmare")
	rl.DisableCursor()

	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	game := NewGame()

	for !rl.WindowShouldClose() {
		dt := rl.GetFrameTime()

		game.Update(dt)

		rl.BeginDrawing()
		game.Draw()
		rl.EndDrawing()
	}
}
