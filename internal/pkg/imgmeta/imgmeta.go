// Package imgmeta removes metadata (EXIF with GPS position and camera
// details, XMP, IPTC, comments, text chunks) from uploaded JPEG, PNG and
// WebP images without re-encoding the pixels.
//
// The only EXIF value kept is a JPEG's orientation: phones store a rotated
// shot as-is plus that flag, so dropping it would show the photo sideways.
package imgmeta

import (
	"bytes"
	"encoding/binary"
	"errors"
)

// ErrMalformed is returned for data that is not a well-formed image of the
// given type.
var ErrMalformed = errors.New("malformed image")

// Strip returns data without metadata. ext is the stored file extension
// (".jpg", ".png" or ".webp"); any other extension is returned unchanged.
func Strip(data []byte, ext string) ([]byte, error) {
	switch ext {
	case ".jpg":
		return stripJPEG(data)
	case ".png":
		return stripPNG(data)
	case ".webp":
		return stripWebP(data)
	default:
		return data, nil
	}
}

// JPEG markers.
const (
	markerSOI   = 0xD8
	markerEOI   = 0xD9
	markerSOS   = 0xDA
	markerAPP0  = 0xE0
	markerAPP1  = 0xE1
	markerAPP2  = 0xE2
	markerAPP14 = 0xEE
	markerCOM   = 0xFE
	markerTEM   = 0x01
	markerRST0  = 0xD0
	markerRST7  = 0xD7
)

var (
	exifHeader = []byte("Exif\x00\x00")
	jfifHeader = []byte("JFIF\x00")
	iccHeader  = []byte("ICC_PROFILE\x00")
	adobeHdr   = []byte("Adobe")
)

// stripJPEG copies the segments a decoder needs (tables, frame, scans) plus
// JFIF, ICC color profile and Adobe color-transform segments; every other
// APPn segment and comment is dropped, and the EXIF segment is replaced by
// a minimal one holding only the orientation (when not the default). Data
// after EOI (e.g. appended preview or depth images) is dropped too.
func stripJPEG(data []byte) ([]byte, error) {
	if len(data) < 4 || data[0] != 0xFF || data[1] != markerSOI {
		return nil, ErrMalformed
	}
	out := make([]byte, 0, len(data))
	out = append(out, 0xFF, markerSOI)
	exifDone := false

	pos := 2
	for {
		// Marker: 0xFF (fill bytes allowed) then the code.
		if pos >= len(data) || data[pos] != 0xFF {
			return nil, ErrMalformed
		}
		for pos < len(data) && data[pos] == 0xFF {
			pos++
		}
		if pos >= len(data) {
			return nil, ErrMalformed
		}
		marker := data[pos]
		pos++

		switch {
		case marker == markerEOI:
			return append(out, 0xFF, markerEOI), nil
		case marker == markerTEM || (marker >= markerRST0 && marker <= markerRST7):
			out = append(out, 0xFF, marker)
			continue
		}

		if pos+2 > len(data) {
			return nil, ErrMalformed
		}
		segLen := int(binary.BigEndian.Uint16(data[pos:]))
		if segLen < 2 || pos+segLen > len(data) {
			return nil, ErrMalformed
		}
		payload := data[pos+2 : pos+segLen]
		segment := data[pos-2 : pos+segLen] // FF marker len payload
		pos += segLen

		switch {
		case marker == markerAPP1 && bytes.HasPrefix(payload, exifHeader):
			if !exifDone {
				exifDone = true
				if o := exifOrientation(payload[len(exifHeader):]); o > 1 {
					out = append(out, orientationSegment(o)...)
				}
			}
		case marker == markerAPP0 && bytes.HasPrefix(payload, jfifHeader),
			marker == markerAPP2 && bytes.HasPrefix(payload, iccHeader),
			marker == markerAPP14 && bytes.HasPrefix(payload, adobeHdr):
			out = append(out, 0xFF, marker)
			out = append(out, segment[2:]...)
		case marker >= markerAPP0 && marker <= 0xEF, marker == markerCOM:
			// metadata: dropped
		default:
			out = append(out, 0xFF, marker)
			out = append(out, segment[2:]...)
		}

		if marker == markerSOS {
			// Entropy-coded data runs until a marker other than a stuffed
			// 0xFF00 or a restart marker.
			start := pos
			for {
				if pos+1 >= len(data) {
					return nil, ErrMalformed
				}
				if data[pos] == 0xFF {
					next := data[pos+1]
					if next != 0x00 && (next < markerRST0 || next > markerRST7) && next != 0xFF {
						break
					}
				}
				pos++
			}
			out = append(out, data[start:pos]...)
		}
	}
}

// exifOrientation reads tag 0x0112 from IFD0 of a TIFF structure; 0 when
// absent or unreadable.
func exifOrientation(tiff []byte) uint16 {
	if len(tiff) < 8 {
		return 0
	}
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 0
	}
	if order.Uint16(tiff[2:]) != 42 {
		return 0
	}
	ifd := int(order.Uint32(tiff[4:]))
	if ifd < 8 || ifd+2 > len(tiff) {
		return 0
	}
	count := int(order.Uint16(tiff[ifd:]))
	for i := range count {
		entry := ifd + 2 + i*12
		if entry+12 > len(tiff) {
			return 0
		}
		const tagOrientation, typeShort = 0x0112, 3
		if order.Uint16(tiff[entry:]) == tagOrientation && order.Uint16(tiff[entry+2:]) == typeShort {
			if v := order.Uint16(tiff[entry+8:]); v >= 1 && v <= 8 {
				return v
			}
			return 0
		}
	}
	return 0
}

// orientationSegment is an APP1 EXIF segment whose IFD0 holds only the
// orientation tag.
func orientationSegment(orientation uint16) []byte {
	tiff := []byte{
		'I', 'I', 42, 0, 8, 0, 0, 0, // little-endian header, IFD0 at 8
		1, 0, // one entry
		0x12, 0x01, 3, 0, 1, 0, 0, 0, byte(orientation), byte(orientation >> 8), 0, 0, // 0x0112 SHORT x1
		0, 0, 0, 0, // no next IFD
	}
	payloadLen := len(exifHeader) + len(tiff)
	seg := make([]byte, 0, 4+payloadLen)
	seg = append(seg, 0xFF, markerAPP1, byte((payloadLen+2)>>8), byte(payloadLen+2))
	seg = append(seg, exifHeader...)
	return append(seg, tiff...)
}

var pngSignature = []byte("\x89PNG\r\n\x1a\n")

// pngDropped are the ancillary chunks that carry metadata.
var pngDropped = map[string]bool{"eXIf": true, "tEXt": true, "zTXt": true, "iTXt": true, "tIME": true}

// stripPNG drops metadata chunks and anything after IEND.
func stripPNG(data []byte) ([]byte, error) {
	if !bytes.HasPrefix(data, pngSignature) {
		return nil, ErrMalformed
	}
	out := make([]byte, 0, len(data))
	out = append(out, pngSignature...)
	pos := len(pngSignature)
	for {
		if pos+8 > len(data) {
			return nil, ErrMalformed
		}
		n := int(binary.BigEndian.Uint32(data[pos:]))
		end := pos + 12 + n // length, type, data, CRC
		if n < 0 || end > len(data) || end < pos {
			return nil, ErrMalformed
		}
		typ := string(data[pos+4 : pos+8])
		if !pngDropped[typ] {
			out = append(out, data[pos:end]...)
		}
		pos = end
		if typ == "IEND" {
			return out, nil
		}
	}
}

// WebP VP8X feature flags for metadata chunks.
const (
	vp8xFlagEXIF = 0x08
	vp8xFlagXMP  = 0x04
)

// stripWebP drops the EXIF and XMP chunks and clears their VP8X flags.
func stripWebP(data []byte) ([]byte, error) {
	if len(data) < 12 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return nil, ErrMalformed
	}
	riffEnd := 8 + int(binary.LittleEndian.Uint32(data[4:]))
	if riffEnd > len(data) || riffEnd < 12 {
		return nil, ErrMalformed
	}
	out := make([]byte, 12, len(data))
	copy(out, data[:12])
	pos := 12
	for pos < riffEnd {
		if pos+8 > riffEnd {
			return nil, ErrMalformed
		}
		n := int(binary.LittleEndian.Uint32(data[pos+4:]))
		end := pos + 8 + n + n%2 // chunks are padded to an even size
		if n < 0 || end > riffEnd || end < pos {
			return nil, ErrMalformed
		}
		switch string(data[pos : pos+4]) {
		case "EXIF", "XMP ":
		case "VP8X":
			start := len(out)
			out = append(out, data[pos:end]...)
			if n > 0 {
				out[start+8] &^= vp8xFlagEXIF | vp8xFlagXMP
			}
		default:
			out = append(out, data[pos:end]...)
		}
		pos = end
	}
	binary.LittleEndian.PutUint32(out[4:], uint32(len(out)-8)) //nolint:gosec // len(out) <= len(data), which fit in uint32
	return out, nil
}
