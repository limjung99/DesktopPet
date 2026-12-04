package main

import (
	"image"
	"image/color"
)

func newBirthdayHat(scale float64) *sprite {
	img := image.NewNRGBA(image.Rect(0, 0, 35, 36))
	outline := color.NRGBA{89, 35, 97, 255}
	pink := color.NRGBA{237, 85, 150, 255}
	gold := color.NRGBA{255, 210, 92, 255}
	for y := 6; y < 36; y++ {
		halfWidth := 1 + (y-6)*16/29
		for x := 17 - halfWidth; x <= 17+halfWidth; x++ {
			c := pink
			switch {
			case x == 17-halfWidth || x == 17+halfWidth || y == 35:
				c = outline
			case y >= 31 || (x+2*y)%13 < 3:
				c = gold
			}
			img.SetNRGBA(x, y, c)
		}
	}
	for y := 0; y <= 8; y++ {
		for x := 13; x <= 21; x++ {
			radiusSquared := (x-17)*(x-17) + (y-4)*(y-4)
			if radiusSquared <= 17 {
				c := gold
				if radiusSquared > 10 {
					c = outline
				}
				img.SetNRGBA(x, y, c)
			}
		}
	}
	return fromImage(img, scale)
}

// Find the center of the top of the head, ignoring faint pixels along the edge.
func headAnchor(frame *sprite) image.Point {
	top := -1
	minX, maxX := frame.w, -1
	depth := max(1, frame.w/12)
	for y := 0; y < frame.h && (top < 0 || y < top+depth); y++ {
		for x := 0; x < frame.w; x++ {
			if frame.pix[(y*frame.w+x)*4+3] < 128 {
				continue
			}
			if top < 0 {
				top = y
			}
			minX, maxX = min(minX, x), max(maxX, x)
		}
	}
	if top < 0 {
		return image.Pt(frame.w/2, 0)
	}
	return image.Pt((minX+maxX)/2, min(frame.h, top+depth))
}
