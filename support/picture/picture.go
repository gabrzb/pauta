package picture

import (
	"errors"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
)

const maxPixels = 50_000_000

var ErrTooBig = errors.New("picture: too many pixels")

// Check reads only the header: a small file can unfold into gigabytes.
func Check(file io.Reader) error {
	size, _, err := image.DecodeConfig(file)
	if err != nil {
		return err
	}
	if size.Width < 1 || size.Height < 1 || size.Width > maxPixels/size.Height {
		return ErrTooBig
	}

	return nil
}

func Decode(file io.ReadSeeker) (image.Image, error) {
	if err := Check(file); err != nil {
		return nil, err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(file)

	return img, err
}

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
