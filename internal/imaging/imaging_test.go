package imaging

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

// photo returns a JPEG whose left half is red and right half blue, tagged with
// the given EXIF orientation.
func photo(t *testing.T, w, h, orientation int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.RGBA{R: 255, A: 255}
			if x >= w/2 {
				c = color.RGBA{B: 255, A: 255}
			}
			img.Set(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	exif := append([]byte("Exif\x00\x00MM\x00\x2a\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00"),
		byte(orientation), 0, 0, 0, 0, 0, 0)
	size := len(exif) + 2
	out := append([]byte{0xFF, 0xD8, 0xFF, 0xE1, byte(size >> 8), byte(size)}, exif...)
	return append(out, b.Bytes()[2:]...)
}

func TestProcessRotatesShrinksAndStripsMetadata(t *testing.T) {
	full, thumb, err := Process(photo(t, 2400, 1200, 6))
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(full))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 1000 || b.Dy() != 2000 {
		t.Errorf("size %v, want 1000x2000", b)
	}
	// Orientation 6 turns the image clockwise, so left becomes top.
	if r, _, b, _ := img.At(500, 100).RGBA(); r < b {
		t.Error("the red half should be at the top")
	}
	if bytes.Contains(full, []byte("Exif")) || bytes.Contains(thumb, []byte("Exif")) {
		t.Error("metadata was kept")
	}
	if c, _ := jpeg.DecodeConfig(bytes.NewReader(thumb)); c.Height != thumbSize {
		t.Errorf("thumbnail height %d", c.Height)
	}
}

func TestProcessRejectsOtherFiles(t *testing.T) {
	if _, _, err := Process([]byte("<svg onload=alert(1)>")); err != ErrFormat {
		t.Errorf("got %v", err)
	}
	if exifOrientation([]byte{0xFF, 0xD8, 0xFF, 0xE1, 0xFF, 0xFF}) != 1 {
		t.Error("a truncated header must be ignored")
	}
}
