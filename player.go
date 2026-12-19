package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Player struct {
	Position rl.Vector3
	Size     rl.Vector3
	Yaw      float32
}

func (p *Player) Draw() {
	rl.PushMatrix()
	rl.Translatef(p.Position.X, p.Position.Y+p.Size.Y/2, p.Position.Z)
	rl.Rotatef(p.Yaw*(180/math.Pi), 0, 1, 0)

	rl.DrawCube(
		rl.NewVector3(0, 0, 0), p.Size.X, p.Size.Y, p.Size.Z, rl.Red,
	)

	rl.PopMatrix()
}

func (p *Player) UpdateTank(dt float32, moveSpeed float32, yawSpeed float32) {
	forwardX := math.Sin(float64(p.Yaw))
	forwardZ := math.Cos(float64(p.Yaw))

	if rl.IsKeyDown(rl.KeyUp) || rl.IsKeyDown(rl.KeyW) {
		p.Position.X += float32(forwardX) * moveSpeed * dt
		p.Position.Z += float32(forwardZ) * moveSpeed * dt
	}
	if rl.IsKeyDown(rl.KeyDown) || rl.IsKeyDown(rl.KeyS) {
		p.Position.X -= float32(forwardX) * moveSpeed * dt
		p.Position.Z -= float32(forwardZ) * moveSpeed * dt
	}
	if rl.IsKeyDown(rl.KeyLeft) || rl.IsKeyDown(rl.KeyA) {
		p.Yaw += yawSpeed * dt
	}
	if rl.IsKeyDown(rl.KeyRight) || rl.IsKeyDown(rl.KeyD) {
		p.Yaw -= yawSpeed * dt
	}
}
