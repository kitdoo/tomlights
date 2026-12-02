package imgmeta

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"slices"
	"testing"
)

func testImage() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 16, 8))
	for x := range 16 {
		for y := range 8 {
			img.Set(x, y, color.RGBA{R: uint8(x * 16), G: uint8(y * 32), B: 128, A: 255})
		}
	}
	return img
}

// exifSegment is an APP1 EXIF segment with the orientation and a fake GPS
// string in IFD0 (big-endian, like many cameras).
func exifSegment(orientation uint16) []byte {
	tiff := []byte{'M', 'M', 0, 42, 0, 0, 0, 8, 0, 1, 0x01, 0x12, 0, 3, 0, 0, 0, 1, byte(orientation >> 8), byte(orientation), 0, 0, 0, 0, 0, 0}
	tiff = append(tiff, []byte("GPS 45.2671N 19.8335E")...)
	payload := slices.Concat(exifHeader, tiff)
	seg := []byte{0xFF, markerAPP1, 0, 0}
	binary.BigEndian.PutUint16(seg[2:], uint16(len(payload)+2)) //nolint:gosec // small test data
	return append(seg, payload...)
}

func comSegment(text string) []byte {
	seg := []byte{0xFF, markerCOM, 0, 0}
	binary.BigEndian.PutUint16(seg[2:], uint16(len(text)+2)) //nolint:gosec // small test data
	return append(seg, text...)
}

func encodeJPEG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, testImage(), &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestStripJPEGKeepsOrientationDropsRest(t *testing.T) {
	plain := encodeJPEG(t)
	// SOI + EXIF + COM + rest of the encoded file + trailing appended data.
	src := append([]byte{0xFF, markerSOI}, exifSegment(6)...)
	src = append(src, comSegment("Shot on SecretPhone")...)
	src = append(src, plain[2:]...)
	src = append(src, []byte("TRAILING-PREVIEW")...)

	out, err := Strip(src, ".jpg")
	if err != nil {
		t.Fatal(err)
	}
	for _, leak := range []string{"GPS", "SecretPhone", "TRAILING"} {
		if bytes.Contains(out, []byte(leak)) {
			t.Errorf("output still contains %q", leak)
		}
	}
	if !bytes.Contains(out, exifHeader) {
		t.Fatal("orientation EXIF segment missing")
	}
	idx := bytes.Index(out, exifHeader)
	if got := exifOrientation(out[idx+len(exifHeader):]); got != 6 {
		t.Errorf("orientation = %d, want 6", got)
	}
	if _, err := jpeg.Decode(bytes.NewReader(out)); err != nil {
		t.Fatalf("stripped JPEG does not decode: %v", err)
	}
}

func TestStripJPEGDefaultOrientationLeavesNoExif(t *testing.T) {
	plain := encodeJPEG(t)
	src := append([]byte{0xFF, markerSOI}, exifSegment(1)...)
	src = append(src, plain[2:]...)
	out, err := Strip(src, ".jpg")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out, exifHeader) {
		t.Error("EXIF kept for the default orientation")
	}
	if !bytes.Equal(out, plain) {
		t.Error("stripping a JPEG without other metadata should give the plain encoding back")
	}
}

func TestStripJPEGRejectsGarbage(t *testing.T) {
	for _, src := range [][]byte{nil, []byte("not a jpeg"), {0xFF, markerSOI, 0xFF, 0xE1, 0xFF, 0xFF}} {
		if _, err := Strip(src, ".jpg"); err == nil {
			t.Errorf("Strip(%q) succeeded", src)
		}
	}
}

func pngChunk(typ string, data []byte) []byte {
	c := make([]byte, 8, 12+len(data))
	binary.BigEndian.PutUint32(c, uint32(len(data))) //nolint:gosec // small test data
	copy(c[4:], typ)
	c = append(c, data...)
	return append(c, 0, 0, 0, 0) // CRC is not checked by Strip
}

func TestStripPNG(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, testImage()); err != nil {
		t.Fatal(err)
	}
	plain := buf.Bytes()
	// Insert a text chunk right after IHDR (signature 8 + IHDR 25 bytes).
	src := slices.Clone(plain[:33])
	src = append(src, pngChunk("tEXt", []byte("Author\x00Secret Person"))...)
	src = append(src, plain[33:]...)
	src = append(src, []byte("TRAILING")...)

	out, err := Strip(src, ".png")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, plain) {
		t.Error("stripped PNG differs from the plain encoding")
	}
	if _, err := Strip([]byte("\x89PNG\r\n\x1a\n\x00\x00"), ".png"); err == nil {
		t.Error("truncated PNG accepted")
	}
}

func riffChunk(fourcc string, data []byte) []byte {
	c := make([]byte, 8, 8+len(data)+1)
	copy(c, fourcc)
	binary.LittleEndian.PutUint32(c[4:], uint32(len(data))) //nolint:gosec // small test data
	c = append(c, data...)
	if len(data)%2 == 1 {
		c = append(c, 0)
	}
	return c
}

func webp(chunks ...[]byte) []byte {
	body := []byte("WEBP")
	for _, c := range chunks {
		body = append(body, c...)
	}
	out := []byte("RIFF\x00\x00\x00\x00")
	binary.LittleEndian.PutUint32(out[4:], uint32(len(body))) //nolint:gosec // small test data
	return append(out, body...)
}

func TestStripWebP(t *testing.T) {
	vp8x := []byte{vp8xFlagEXIF | vp8xFlagXMP | 0x10, 0, 0, 0, 15, 0, 0, 7, 0, 0}
	bitstream := riffChunk("VP8L", []byte{0x2f, 1, 2, 3, 4})
	src := webp(riffChunk("VP8X", vp8x), bitstream, riffChunk("EXIF", []byte("GPS secret")), riffChunk("XMP ", []byte("<x/>")))

	out, err := Strip(src, ".webp")
	if err != nil {
		t.Fatal(err)
	}
	wantVP8X := slices.Clone(vp8x)
	wantVP8X[0] = 0x10
	if want := webp(riffChunk("VP8X", wantVP8X), bitstream); !bytes.Equal(out, want) {
		t.Errorf("stripped WebP:\n got %q\nwant %q", out, want)
	}
}
