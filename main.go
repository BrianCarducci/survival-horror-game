package main

import rl "github.com/gen2brain/raylib-go/raylib"

func main() {
	rl.InitWindow(800, 600, "Hello World")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	speed := float32(300)

	x := float32(0.0)
	y := float32(0.0)

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.DrawFPS(100, 100)

		dt := rl.GetFrameTime()

		if rl.IsKeyDown(rl.KeyRight) {
			x += speed * dt
		}
		if rl.IsKeyDown(rl.KeyLeft) {
			x -= speed * dt
		}
		if rl.IsKeyDown(rl.KeyUp) {
			y -= speed * dt
		}
		if rl.IsKeyDown(rl.KeyDown) {
			y += speed * dt
		}

		rl.ClearBackground(rl.RayWhite)
		rl.DrawText("poop my pants", int32(x), int32(y), 20, rl.LightGray)

		rl.EndDrawing()
	}
}
