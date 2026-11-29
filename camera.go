package main

import "math"

// Camera 是针孔相机，look/lookAt 决定朝向，fov 为竖直视场角（弧度）。
type Camera struct {
	origin, lowerLeft, horizontal, vertical Vec3
	forward, right, upV                     Vec3
}

func NewCamera(eye, target Vec3, fovY, aspect float64) *Camera {
	forward := target.Sub(eye).Normalize()
	worldUp := Vec3{0, 1, 0}
	right := forward.Cross(worldUp).Normalize()
	upV := right.Cross(forward).Normalize()
	halfH := math.Tan(fovY / 2)
	halfW := halfH * aspect
	ll := eye.Add(forward).
		Sub(right.Scale(halfW)).
		Sub(upV.Scale(halfH))
	return &Camera{
		origin:     eye,
		forward:    forward,
		right:      right,
		upV:        upV,
		lowerLeft:  ll,
		horizontal: right.Scale(2 * halfW),
		vertical:   upV.Scale(2 * halfH),
	}
}

// Ray 生成归一化像素坐标 (u,v)∈[0,1] 对应的光线。
func (c *Camera) Ray(u, v float64) Ray {
	target := c.lowerLeft.Add(c.horizontal.Scale(u)).Add(c.vertical.Scale(v))
	return Ray{Origin: c.origin, Dir: target.Sub(c.origin).Normalize()}
}
