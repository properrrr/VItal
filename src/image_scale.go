package main

import (
	"image"
	"image/color"
	"math"
)

const modArtSize = 64
const modThumbnailSize = 40

var listArtBackground = color.NRGBA{245, 243, 249, 255}

// areaRGBA integrates each source-pixel footprint into an output pixel and
// composites premultiplied alpha onto the desired background. Unlike nearest
// neighbor, slanted edges remain anti-aliased at normal and high DPI.
func areaRGBA(im image.Image, width, height int, bg color.NRGBA) []byte {
	if width <= 0 || height <= 0 {
		return nil
	}
	out := make([]byte, width*height*4)
	bounds := im.Bounds()
	if bounds.Empty() {
		return out
	}
	sx, sy := float64(bounds.Dx())/float64(width), float64(bounds.Dy())/float64(height)
	for y := 0; y < height; y++ {
		y0, y1 := float64(y)*sy, float64(y+1)*sy
		for x := 0; x < width; x++ {
			x0, x1 := float64(x)*sx, float64(x+1)*sx
			var rr, gg, bb, weight float64
			for iy := int(y0); iy < int(math.Ceil(y1)) && iy < bounds.Dy(); iy++ {
				wy := math.Min(y1, float64(iy+1)) - math.Max(y0, float64(iy))
				if wy <= 0 {
					continue
				}
				for ix := int(x0); ix < int(math.Ceil(x1)) && ix < bounds.Dx(); ix++ {
					wx := math.Min(x1, float64(ix+1)) - math.Max(x0, float64(ix))
					if wx <= 0 {
						continue
					}
					w := wx * wy
					r, g, b, a := im.At(bounds.Min.X+ix, bounds.Min.Y+iy).RGBA()
					rr += (float64(r) + float64(bg.R)*float64(65535-a)/255) * w
					gg += (float64(g) + float64(bg.G)*float64(65535-a)/255) * w
					bb += (float64(b) + float64(bg.B)*float64(65535-a)/255) * w
					weight += w
				}
			}
			i := (y*width + x) * 4
			if weight > 0 {
				out[i] = byte(math.Min(255, rr/weight/257+0.5))
				out[i+1] = byte(math.Min(255, gg/weight/257+0.5))
				out[i+2] = byte(math.Min(255, bb/weight/257+0.5))
			}
			out[i+3] = 255
		}
	}
	return out
}
func squareArtwork(im image.Image) []byte {
	b := im.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}
	dw, dh := modArtSize, modArtSize
	if w > h {
		dh = modArtSize * h / w
	} else {
		dw = modArtSize * w / h
	}
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}
	resized := areaRGBA(im, dw, dh, listArtBackground)
	out := make([]byte, modArtSize*modArtSize*4)
	for i := 0; i < len(out); i += 4 {
		out[i], out[i+1], out[i+2], out[i+3] = 245, 243, 249, 255
	}
	for y := 0; y < dh; y++ {
		i := ((y+(modArtSize-dh)/2)*modArtSize + (modArtSize-dw)/2) * 4
		copy(out[i:i+dw*4], resized[y*dw*4:(y+1)*dw*4])
	}
	return out
}
func placeholderArtwork() []byte {
	pixels := make([]byte, modArtSize*modArtSize*4)
	for i := 0; i < modArtSize*modArtSize; i++ {
		x, y := i%modArtSize, i/modArtSize
		r, g, b := byte(245), byte(243), byte(249)
		if x >= 10 && x < 54 && y >= 10 && y < 54 {
			r, g, b = 116, 80, 173
		}
		if x >= 20 && x < 44 && y >= 26 && y < 38 {
			r, g, b = 225, 209, 255
		}
		pixels[i*4], pixels[i*4+1], pixels[i*4+2], pixels[i*4+3] = r, g, b, 255
	}
	return pixels
}
func resizedModArtwork(pixels []byte, size int) []byte {
	if len(pixels) != modArtSize*modArtSize*4 {
		pixels = placeholderArtwork()
	}
	im := &image.NRGBA{Pix: pixels, Stride: modArtSize * 4, Rect: image.Rect(0, 0, modArtSize, modArtSize)}
	return areaRGBA(im, size, size, listArtBackground)
}
