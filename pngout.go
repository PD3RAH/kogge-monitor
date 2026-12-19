package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
)

// pngDataURL maakt een data-URL van een RGB-beeld, voor weergave in de interface.
func pngDataURL(rgb []byte, w, h int) string {
	if w <= 0 || h <= 0 || len(rgb) < w*h*3 {
		return ""
	}
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 3
			im.SetRGBA(x, y, color.RGBA{rgb[i], rgb[i+1], rgb[i+2], 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

// decodeImageToRGB zet een geüploade afbeelding (PNG/JPEG) om naar ruwe RGB.
func decodeImageToRGB(data []byte) ([]byte, int, int, error) {
	im, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, 0, 0, err
	}
	b := im.Bounds()
	w, h := b.Dx(), b.Dy()
	out := make([]byte, w*h*3)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bb, _ := im.At(b.Min.X+x, b.Min.Y+y).RGBA()
			i := (y*w + x) * 3
			out[i], out[i+1], out[i+2] = byte(r>>8), byte(g>>8), byte(bb>>8)
		}
	}
	return out, w, h, nil
}
