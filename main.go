package main

import rl "github.com/gen2brain/raylib-go/raylib"

func main() {
	rl.InitWindow(800, 600, "Hello World")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	speed := float32(300)

	x := float32(300)
	y := float32(300)

	camera := rl.Camera3D{
		Position:   rl.NewVector3(0, 5, 10),
		Target:     rl.NewVector3(0, 0, 0),
		Up:         rl.NewVector3(0, 1, 0),
		Fovy:       45,
		Projection: rl.CameraPerspective,
	}

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()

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

		rl.ClearBackground(rl.DarkGray)

		rl.BeginMode3D(camera)

		rl.DrawGrid(10, 1)
		rl.DrawCube(rl.NewVector3(0, 0.5, 0), 5, 5, 5, rl.Red)

		rl.EndMode3D()

		rl.DrawFPS(0, 0)

		rl.DrawText("poop my pants", int32(x), int32(y), 20, rl.LightGray)

		rl.EndDrawing()
	}
}
