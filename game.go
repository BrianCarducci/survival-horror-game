package main

import rl "github.com/gen2brain/raylib-go/raylib"

var freeCamEnabled = false

type Game struct {
	Camera    rl.Camera
	Player    Player
	MoveSpeed float32
	YawSpeed  float32
}

func NewGame() Game {
	return Game{
		Camera: rl.Camera3D{
			Position:   rl.NewVector3(4.5, 5.0, 4.5),
			Target:     rl.NewVector3(0, 0, 0),
			Up:         rl.NewVector3(0, 1, 0),
			Fovy:       45,
			Projection: rl.CameraPerspective,
		},
		Player: Player{
			Position: rl.NewVector3(0, 0, 0),
			Size:     rl.NewVector3(0.5, 2, 1),
			Yaw:      0,
		},
		MoveSpeed: 5,
		YawSpeed:  1.5,
	}
}

func (g *Game) Update(dt float32) {
	if rl.IsKeyPressed(rl.KeyTab) {
		freeCamEnabled = !freeCamEnabled
	}

	if !freeCamEnabled {
		g.Player.UpdateTank(dt, g.MoveSpeed, g.YawSpeed)
	}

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

	//player
	g.Player.Draw()

	rl.EndMode3D()

	rl.DrawFPS(0, 0)

	if freeCamEnabled {
		rl.DrawText("FREE CAM ENABLED", 300, 300, 12, rl.White)
		rl.UpdateCamera(&g.Camera, rl.CameraFree)
	}
}
