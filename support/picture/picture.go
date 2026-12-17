// Package picture scales pictures.
package picture

import (
	"image"
	"image/color"
)

// Scale draws the part of img inside from on w by h pixels, averaging the
// source pixels each one covers.
func Scale(img image.Image, from image.Rectangle, w, h int) image.Image {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		sy0, sy1 := from.Min.Y+y*from.Dy()/h, max(from.Min.Y+(y+1)*from.Dy()/h, from.Min.Y+y*from.Dy()/h+1)
		for x := range w {
			sx0, sx1 := from.Min.X+x*from.Dx()/w, max(from.Min.X+(x+1)*from.Dx()/w, from.Min.X+x*from.Dx()/w+1)
			var r, g, b, a, n uint32
			for sy := sy0; sy < sy1; sy++ {
				for sx := sx0; sx < sx1; sx++ {
					cr, cg, cb, ca := img.At(sx, sy).RGBA()
					r, g, b, a, n = r+cr, g+cg, b+cb, a+ca, n+1
				}
			}
			dst.Set(x, y, color.RGBA64{uint16(r / n), uint16(g / n), uint16(b / n), uint16(a / n)})
		}
	}

	return dst
}
