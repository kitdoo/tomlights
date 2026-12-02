package catalogpdf

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"image/jpeg"

	"github.com/signintech/gopdf"

	_ "golang.org/x/image/webp" // product uploads may be WebP
	_ "image/png"               // product uploads may be PNG

	xdraw "golang.org/x/image/draw"
)

// Static pictures of the printed site, scaled down (web/public/images).
//
//go:embed assets/images/*.jpg
var imagesFS embed.FS

// dpi is the print resolution pictures are resampled to.
const dpi = 200

func pxFor(mm float64) int { return int(mm / 25.4 * dpi) }

func asset(name string) []byte {
	b, err := imagesFS.ReadFile("assets/images/" + name)
	if err != nil {
		panic(err) // embedded at build time
	}
	return b
}

func decode(data []byte) (image.Image, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	return img, err
}

func toJPEG(img image.Image) (gopdf.ImageHolder, error) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	return gopdf.ImageHolderByBytes(buf.Bytes())
}

// contain fits img into a w×h mm box on a white background, centered
// (CSS object-contain), resampled for print.
func contain(img image.Image, w, h float64) (gopdf.ImageHolder, error) {
	bw, bh := pxFor(w), pxFor(h)
	sb := img.Bounds()
	scale := min(float64(bw)/float64(sb.Dx()), float64(bh)/float64(sb.Dy()))
	dw, dh := int(float64(sb.Dx())*scale), int(float64(sb.Dy())*scale)
	dst := image.NewRGBA(image.Rect(0, 0, bw, bh))
	xdraw.Draw(dst, dst.Bounds(), &image.Uniform{C: color.White}, image.Point{}, xdraw.Src)
	off := image.Pt((bw-dw)/2, (bh-dh)/2)
	xdraw.CatmullRom.Scale(dst, image.Rectangle{Min: off, Max: off.Add(image.Pt(dw, dh))}, img, sb, xdraw.Over, nil)
	return toJPEG(dst)
}

// cover fills a w×h mm box with img, cropped around (fx, fy) — the
// fractions of CSS object-position.
func cover(img image.Image, w, h, fx, fy float64) (gopdf.ImageHolder, error) {
	bw, bh := pxFor(w), pxFor(h)
	sb := img.Bounds()
	scale := max(float64(bw)/float64(sb.Dx()), float64(bh)/float64(sb.Dy()))
	cw, ch := int(float64(bw)/scale), int(float64(bh)/scale)
	x0 := sb.Min.X + int(float64(sb.Dx()-cw)*fx)
	y0 := sb.Min.Y + int(float64(sb.Dy()-ch)*fy)
	dst := image.NewRGBA(image.Rect(0, 0, bw, bh))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, image.Rect(x0, y0, x0+cw, y0+ch), xdraw.Src, nil)
	return toJPEG(dst)
}

// image draws a prepared picture at (x, y), w×h mm.
func (d *doc) image(h gopdf.ImageHolder, x, y, w, hh float64) {
	if h == nil {
		return
	}
	d.fail(d.g.ImageByHolderWithOptions(h, gopdf.ImageOptions{X: x, Y: y, Rect: &gopdf.Rect{W: w, H: hh}}))
}
