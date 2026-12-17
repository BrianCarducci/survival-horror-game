package main

import rl "github.com/gen2brain/raylib-go/raylib"

type Game struct {
	Camera    rl.Camera
	MoveSpeed float32
	YawSpeed  float32
}

func NewGame() Game {
	return Game{
		Camera: rl.Camera3D{
			Position:   rl.NewVector3(0, 1, 4),
			Target:     rl.NewVector3(0, 0, 0),
			Up:         rl.NewVector3(0, 1, 0),
			Fovy:       45,
			Projection: rl.CameraPerspective,
		},
		MoveSpeed: 10,
		YawSpeed:  1.5,
	}
}

func (g *Game) Update(dt float32) {
	// if rl.IsKeyDown(rl.KeyRight) || rl.IsKeyDown(rl.KeyD) {
	// 	rl.CameraMoveRight(&g.Camera, g.MoveSpeed*dt, 1)
	// }
	// if rl.IsKeyDown(rl.KeyLeft) || rl.IsKeyDown(rl.KeyA) {
	// 	rl.CameraMoveRight(&g.Camera, -g.MoveSpeed*dt, 1)
	// }
	// if rl.IsKeyDown(rl.KeyUp) || rl.IsKeyDown(rl.KeyW) {
	// 	rl.CameraMoveForward(&g.Camera, g.MoveSpeed*dt, 1)
	// }
	// if rl.IsKeyDown(rl.KeyDown) || rl.IsKeyDown(rl.KeyS) {
	// 	rl.CameraMoveForward(&g.Camera, -g.MoveSpeed*dt, 1)
	// }
	// if rl.IsKeyDown(rl.KeyE) {
	// 	rl.CameraYaw(&g.Camera, -g.YawSpeed*dt, 1)
	// }
	// if rl.IsKeyDown(rl.KeyQ) {
	// 	rl.CameraYaw(&g.Camera, g.YawSpeed*dt, 1)
	// }
	rl.UpdateCamera(&g.Camera, rl.CameraFirstPerson)
}

func (g *Game) Draw() {
	rl.ClearBackground(rl.DarkGray)

	rl.BeginMode3D(g.Camera)

	rl.DrawGrid(12, 1)

	// floor
	rl.DrawCube(rl.NewVector3(0, -0.1, 0), 12, 0.2, 12, rl.DarkBrown)

	// ceiling
	rl.DrawCube(rl.NewVector3(0, 6, 0), 12, 0.2, 12, rl.Beige)

	//walls
	rl.DrawCube(rl.NewVector3(5.9, 2.95, 0), 0.2, 5.9, 12, rl.Brown)
	rl.DrawCube(rl.NewVector3(-5.9, 2.95, 0), 0.2, 5.9, 12, rl.Brown)
	rl.DrawCube(rl.NewVector3(0, 2.95, 5.9), 12, 5.9, 0.2, rl.Brown)
	rl.DrawCube(rl.NewVector3(0, 2.95, -5.9), 12, 5.9, 0.2, rl.Brown)

	rl.EndMode3D()

	rl.DrawFPS(0, 0)
}
