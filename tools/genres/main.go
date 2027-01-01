// Команда genres рисует значок Сейфа и собирает ресурсы Windows:
// значок, манифест и сведения о версии — в rsrc_windows_amd64.syso.
// Go сам подхватывает этот файл при сборке под windows/amd64.
//
//	go run ./tools/genres -version 0.2.0
package main

import (
	"flag"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"
	"golang.org/x/image/vector"
)

var (
	colBg   = color.NRGBA{0x0F, 0x2A, 0x20, 0xFF} // тёмно-зелёный корпус
	colRim  = color.NRGBA{0x2C, 0x5E, 0x48, 0xFF} // светлая кромка корпуса
	colMint = color.NRGBA{0x78, 0xD6, 0xAA, 0xFF} // акцент, как в интерфейсе
)

func main() {
	ver := flag.String("version", "0.0.0", "версия для сведений о файле")
	out := flag.String("o", "rsrc_windows_amd64.syso", "куда записать ресурсы")
	assets := flag.String("assets", "assets", "куда положить seif.ico и превью")
	exe := flag.String("exe", "seif.exe", "имя программы для сведений о файле")
	flag.Parse()

	sizes := []int{16, 20, 24, 32, 40, 48, 64, 128, 256}
	imgs := make([]image.Image, 0, len(sizes))
	for _, s := range sizes {
		imgs = append(imgs, drawIcon(s))
	}
	icon, err := winres.NewIconFromImages(imgs)
	check(err)

	rs := &winres.ResourceSet{}
	check(rs.SetIcon(winres.Name("APP"), icon))
	check(rs.SetIcon(winres.ID(2), icon)) // по номеру значок берёт окно (cmd/seifwindow)
	rs.SetManifest(winres.AppManifest{
		Description:         "Сейф — менеджер паролей",
		Compatibility:       winres.Win10AndAbove,
		ExecutionLevel:      winres.AsInvoker,
		DPIAwareness:        winres.DPIPerMonitorV2,
		LongPathAware:       true,
		UseCommonControlsV6: true,
	})
	vi := version.Info{}
	vi.SetFileVersion(*ver)
	vi.SetProductVersion(*ver)
	for k, v := range map[string]string{
		version.ProductName:      "Сейф",
		version.FileDescription:  "Сейф — менеджер паролей",
		version.InternalName:     strings.TrimSuffix(*exe, ".exe"),
		version.OriginalFilename: *exe,
	} {
		check(vi.Set(version.LangNeutral, k, v))
	}
	rs.SetVersionInfo(vi)

	f, err := os.Create(*out)
	check(err)
	check(rs.WriteObject(f, winres.ArchAMD64))
	check(f.Close())

	check(os.MkdirAll(*assets, 0o755))
	ico, err := os.Create(filepath.Join(*assets, "seif.ico"))
	check(err)
	check(icon.SaveICO(ico))
	check(ico.Close())
	// Значок для магазина Chrome: рисунок 96×96 с прозрачными полями.
	store := image.NewNRGBA(image.Rect(0, 0, 128, 128))
	draw.Draw(store, image.Rect(16, 16, 112, 112), drawIcon(96), image.Point{}, draw.Src)
	p, err := os.Create(filepath.Join(*assets, "seif-store.png"))
	check(err)
	check(png.Encode(p, store))
	check(p.Close())
	for _, s := range []int{16, 32, 256} {
		p, err := os.Create(filepath.Join(*assets, "seif-"+itoa(s)+".png"))
		check(err)
		check(png.Encode(p, drawIcon(s)))
		check(p.Close())
	}
	log.Printf("готово: %s, %s/seif.ico", *out, *assets)
}

// drawIcon рисует значок заданного размера: корпус со скруглёнными углами,
// кольцо сейфовой двери и замочная скважина.
func drawIcon(n int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	s := float32(n)
	fill := func(c color.Color, paths ...func(z *vector.Rasterizer)) {
		z := vector.NewRasterizer(n, n)
		for _, p := range paths {
			p(z)
		}
		z.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{})
	}

	pad := 0.03 * s
	r := 0.22 * s
	b := float32(math.Max(1, float64(0.035*s))) // толщина кромки
	fill(colRim, roundRect(pad, pad, s-pad, s-pad, r))
	fill(colBg, roundRect(pad+b, pad+b, s-pad-b, s-pad-b, r-b))

	cx, cy := s/2, s/2
	fill(colMint, circle(cx, cy, 0.31*s))
	fill(colBg, circle(cx, cy, 0.215*s))

	// Риски на кольце, как на дверце сейфа, — только там, где их видно.
	if n >= 48 {
		for i := range 8 {
			a := float64(i) * math.Pi / 4
			fill(colBg, tick(cx, cy, 0.255*s, 0.315*s, 0.018*s, a))
		}
	}

	// Замочная скважина: кружок и расширяющаяся книзу ножка.
	fill(colMint,
		circle(cx, cy-0.045*s, 0.07*s),
		poly(cx-0.028*s, cy-0.02*s, cx+0.028*s, cy-0.02*s, cx+0.055*s, cy+0.12*s, cx-0.055*s, cy+0.12*s),
	)
	return img
}

func roundRect(x0, y0, x1, y1, r float32) func(z *vector.Rasterizer) {
	const k = 0.5523 // приближение четверти окружности кубической кривой
	return func(z *vector.Rasterizer) {
		z.MoveTo(x0+r, y0)
		z.LineTo(x1-r, y0)
		z.CubeTo(x1-r+k*r, y0, x1, y0+r-k*r, x1, y0+r)
		z.LineTo(x1, y1-r)
		z.CubeTo(x1, y1-r+k*r, x1-r+k*r, y1, x1-r, y1)
		z.LineTo(x0+r, y1)
		z.CubeTo(x0+r-k*r, y1, x0, y1-r+k*r, x0, y1-r)
		z.LineTo(x0, y0+r)
		z.CubeTo(x0, y0+r-k*r, x0+r-k*r, y0, x0+r, y0)
		z.ClosePath()
	}
}

func circle(cx, cy, r float32) func(z *vector.Rasterizer) {
	return roundRect(cx-r, cy-r, cx+r, cy+r, r)
}

func poly(pts ...float32) func(z *vector.Rasterizer) {
	return func(z *vector.Rasterizer) {
		z.MoveTo(pts[0], pts[1])
		for i := 2; i+1 < len(pts); i += 2 {
			z.LineTo(pts[i], pts[i+1])
		}
		z.ClosePath()
	}
}

// tick — короткая радиальная риска от радиуса r0 до r1 шириной w под углом a.
func tick(cx, cy, r0, r1, w float32, a float64) func(z *vector.Rasterizer) {
	dx, dy := float32(math.Cos(a)), float32(math.Sin(a))
	px, py := -dy*w/2, dx*w/2
	return poly(
		cx+dx*r0+px, cy+dy*r0+py,
		cx+dx*r1+px, cy+dy*r1+py,
		cx+dx*r1-px, cy+dy*r1-py,
		cx+dx*r0-px, cy+dy*r0-py,
	)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
