package http

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image/gif"
)

// Inspect compressed blocks before DecodeAll: each frame reserves a full RGBA
// canvas in the budget, including tiny delta frames that clients composite.
func validateBannerGIF(data []byte) error {
	invalid := errors.New("El GIF está corrupto o no contiene fotogramas útiles")
	if len(data) < 13 || (string(data[:6]) != "GIF87a" && string(data[:6]) != "GIF89a") {
		return invalid
	}
	width, height := int(binary.LittleEndian.Uint16(data[6:8])), int(binary.LittleEndian.Uint16(data[8:10]))
	fraction := float64(height) * 16 / (float64(width) * 9)
	if width < 1280 || width > 1920 || height < 90 || fraction < 0.08 || fraction > 0.25 {
		return errors.New("Usa un GIF de 1280–1920 px de ancho y altura de 8 % a 25 % de pantalla (mínimo 90 px)")
	}
	pos := 13
	if data[10]&0x80 != 0 {
		pos += 3 * (1 << ((data[10] & 7) + 1))
	}
	take := func(n int) bool {
		if n < 0 || pos > len(data)-n {
			return false
		}
		pos += n
		return true
	}
	blocks := func() bool {
		for {
			if !take(1) {
				return false
			}
			n := int(data[pos-1])
			if n == 0 {
				return true
			}
			if !take(n) {
				return false
			}
		}
	}
	frames, duration, delay := 0, 0, 0
	for pos < len(data) {
		marker := data[pos]
		pos++
		switch marker {
		case 0x21:
			if !take(1) {
				return invalid
			}
			label := data[pos-1]
			if label == 0xf9 {
				if !take(6) {
					return invalid
				}
				b := data[pos-6 : pos]
				if b[0] != 4 || b[5] != 0 {
					return invalid
				}
				delay = int(binary.LittleEndian.Uint16(b[2:4]))
			} else if !blocks() {
				return invalid
			}
		case 0x2c:
			if !take(9) {
				return invalid
			}
			b := data[pos-9 : pos]
			x, y, w, h := int(binary.LittleEndian.Uint16(b[:2])), int(binary.LittleEndian.Uint16(b[2:4])), int(binary.LittleEndian.Uint16(b[4:6])), int(binary.LittleEndian.Uint16(b[6:8]))
			if w == 0 || h == 0 || x+w > width || y+h > height {
				return invalid
			}
			frames++
			if frames > 60 {
				return errors.New("El GIF supera 60 fotogramas")
			}
			if int64(width)*int64(height)*4*int64(frames) > 96<<20 {
				return errors.New("El GIF supera 96 MiB estimados de píxeles decodificados")
			}
			// Clients clamp zero and very short delays; budget at least 20 ms.
			if delay < 2 {
				delay = 2
			}
			duration += delay
			delay = 0
			if duration > 1000 {
				return errors.New("El GIF supera 10 segundos de duración")
			}
			if b[8]&0x80 != 0 && !take(3*(1<<((b[8]&7)+1))) {
				return invalid
			}
			if !take(1) || !blocks() {
				return invalid
			}
		case 0x3b:
			if frames < 2 {
				return errors.New("El GIF debe ser animado y contener al menos 2 fotogramas")
			}
			if pos != len(data) {
				return invalid
			}
			// Pixel decoding is now bounded by the preflight dimensions/frame budget.
			if _, err := gif.DecodeAll(bytes.NewReader(data)); err != nil {
				return invalid
			}
			return nil
		default:
			return invalid
		}
	}
	return invalid
}
