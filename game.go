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
			Position:   rl.NewVector3(0, 5, 10),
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
	if rl.IsKeyDown(rl.KeyRight) || rl.IsKeyDown(rl.KeyD) {
		rl.CameraMoveRight(&g.Camera, g.MoveSpeed*dt, 0)
	}
	if rl.IsKeyDown(rl.KeyLeft) || rl.IsKeyDown(rl.KeyA) {
		rl.CameraMoveRight(&g.Camera, -g.MoveSpeed*dt, 0)
	}
	if rl.IsKeyDown(rl.KeyUp) || rl.IsKeyDown(rl.KeyW) {
		rl.CameraMoveForward(&g.Camera, g.MoveSpeed*dt, 0)
	}
	if rl.IsKeyDown(rl.KeyDown) || rl.IsKeyDown(rl.KeyS) {
		rl.CameraMoveForward(&g.Camera, -g.MoveSpeed*dt, 0)
	}
	if rl.IsKeyDown(rl.KeyE) {
		rl.CameraYaw(&g.Camera, -g.YawSpeed*dt, 0)
	}
	if rl.IsKeyDown(rl.KeyQ) {
		rl.CameraYaw(&g.Camera, g.YawSpeed*dt, 0)
	}
}

func (g *Game) Draw() {
	rl.ClearBackground(rl.DarkGray)

	rl.BeginMode3D(g.Camera)

	rl.DrawGrid(10, 1)
	rl.DrawCube(rl.NewVector3(0, 0.5, 0), 5, 5, 5, rl.Red)

	rl.EndMode3D()

	rl.DrawFPS(0, 0)
}
