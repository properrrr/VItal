package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"unsafe"
)

//go:embed brand.png
var brandPNG []byte

//go:embed by-proper.png
var properPNG []byte

func (n *nativeUI) initBrand() {
	im, e := png.Decode(bytes.NewReader(brandPNG))
	if e != nil {
		return
	}
	width, height := n.scale(325), n.scale(63)
	bmi := struct {
		Size                   uint32
		Width, Height          int32
		Planes, BitCount       uint16
		Compression, SizeImage uint32
		XP, YP                 int32
		Colors, Important      uint32
	}{Size: 40, Width: int32(width), Height: -int32(height), Planes: 1, BitCount: 32}
	var bits uintptr
	bmp := call(g32, "CreateDIBSection", 0, ptr(&bmi), 0, ptr(&bits), 0, 0)
	if bmp == 0 || bits == 0 {
		if bmp != 0 {
			call(g32, "DeleteObject", bmp)
		}
		return
	}
	dst := unsafe.Slice((*byte)(unsafe.Pointer(bits)), width*height*4)
	// Preserve the exact original VItal lettering and pulse, but replace
	// the byline with the user-supplied Bender Regular typography.
	bg := color.NRGBA{32, 25, 48, 255}
	wordmark := image.NewRGBA(image.Rect(0, 0, 720, 232))
	draw.Draw(wordmark, wordmark.Bounds(), im, image.Point{}, draw.Src)
	pixels := make([]byte, width*height*4)
	for i := 0; i < len(pixels); i += 4 {
		pixels[i], pixels[i+1], pixels[i+2], pixels[i+3] = bg.R, bg.G, bg.B, 255
	}
	ww := n.scale(195)
	wordPixels := areaRGBA(wordmark, ww, height, bg)
	for y := 0; y < height; y++ {
		copy(pixels[y*width*4:], wordPixels[y*ww*4:(y+1)*ww*4])
	}
	if byline, err := png.Decode(bytes.NewReader(properPNG)); err == nil {
		bw, bh := n.scale(90), n.scale(18)
		x, y := n.scale(199), n.scale(22)
		byPixels := areaRGBA(byline, bw, bh, bg)
		for j := 0; j < bh; j++ {
			copy(pixels[((y+j)*width+x)*4:], byPixels[j*bw*4:(j+1)*bw*4])
		}
	}
	for i := 0; i < len(pixels); i += 4 {
		dst[i], dst[i+1], dst[i+2], dst[i+3] = pixels[i+2], pixels[i+1], pixels[i], 255
	}
	n.brandBitmap = bmp
	send(n.c[header], 0x172, 0, bmp) // STM_SETIMAGE / IMAGE_BITMAP
}
