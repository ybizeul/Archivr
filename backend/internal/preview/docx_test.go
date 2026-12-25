package preview

import (
	"archive/zip"
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// docxThumb builds a .docx with the body and extra parts, and returns its thumbnail.
func docxThumb(t *testing.T, body string, extra map[string]string) image.Image {
	t.Helper()
	dir := t.TempDir()
	src := filepath.Join(dir, "doc.docx")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	parts := map[string]string{"word/document.xml": `<w:document xmlns:w="w" xmlns:r="r" xmlns:wp="wp" xmlns:a="a"><w:body>` + body + `</w:body></w:document>`}
	for k, v := range extra {
		parts[k] = v
	}
	for name, data := range parts {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(data)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(src, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	c := &Cache{Dir: filepath.Join(dir, "cache")}
	out, err := c.Thumbnail(context.Background(), "abcdef12", src, mimeDOCX)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// ink counts the pixels in the band between two fractions of the height that are not white.
func ink(img image.Image, from, to float64) int {
	b := img.Bounds()
	n := 0
	for y := int(from * float64(b.Dy())); y < int(to*float64(b.Dy())); y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if r, _, _, _ := img.At(x, y).RGBA(); r>>8 < 200 {
				n++
			}
		}
	}
	return n
}

func TestDOCXThumbnailShowsTextOnAPage(t *testing.T) {
	img := docxThumb(t, `<w:p><w:r><w:t>Hello from the first line</w:t></w:r></w:p>`+
		`<w:sectPr><w:pgSz w:w="16838" w:h="11906"/><w:pgMar w:top="1440" w:left="1440" w:right="1440" w:bottom="1440"/></w:sectPr>`, nil)
	if b := img.Bounds(); b.Dx() != Side || b.Dy() >= b.Dx() {
		t.Fatalf("size %v, want a landscape page %d wide", b, Side)
	}
	if ink(img, 0.1, 0.2) == 0 {
		t.Fatal("no text below the top margin")
	}
	if n := ink(img, 0.3, 1); n != 0 {
		t.Fatalf("%d dark pixels below the only line", n)
	}
}

func TestDOCXThumbnailStopsAtThePageEnd(t *testing.T) {
	for name, brk := range map[string]string{
		"page break":    `<w:p><w:r><w:br w:type="page"/></w:r></w:p>`,
		"rendered":      `<w:p><w:r><w:lastRenderedPageBreak/><w:t>Next</w:t></w:r></w:p>`,
		"break before":  `<w:p><w:pPr><w:pageBreakBefore/></w:pPr><w:r><w:t>Next</w:t></w:r></w:p>`,
		"section break": `<w:p><w:pPr><w:sectPr/></w:pPr></w:p>`,
	} {
		t.Run(name, func(t *testing.T) {
			second := strings.Repeat(`<w:p><w:r><w:t>Second page</w:t></w:r></w:p>`, 30)
			img := docxThumb(t, `<w:p><w:r><w:t>First page</w:t></w:r></w:p>`+brk+second, nil)
			if ink(img, 0, 0.15) == 0 || ink(img, 0.2, 1) != 0 {
				t.Fatal("want the first page only")
			}
		})
	}
}

func TestDOCXThumbnailKeepsTheBottomMarginClear(t *testing.T) {
	img := docxThumb(t, strings.Repeat(`<w:p><w:r><w:t>Another line of text</w:t></w:r></w:p>`, 500), nil)
	if ink(img, 0.8, 0.9) == 0 || ink(img, 0.93, 1) != 0 {
		t.Fatal("text should fill the page and stop at the bottom margin")
	}
}

func TestDOCXThumbnailShowsHeaderPicture(t *testing.T) {
	logo := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for i := range 100 {
		logo.Set(i%10, i/10, color.RGBA{R: 255, A: 255})
	}
	var pic bytes.Buffer
	if err := png.Encode(&pic, logo); err != nil {
		t.Fatal(err)
	}
	img := docxThumb(t, `<w:p/><w:sectPr><w:headerReference w:type="default" r:id="rId1"/></w:sectPr>`, map[string]string{
		"word/_rels/document.xml.rels": `<Relationships><Relationship Id="rId1" Target="header1.xml"/></Relationships>`,
		"word/_rels/header1.xml.rels":  `<Relationships><Relationship Id="rId1" Target="media/logo.png"/></Relationships>`,
		"word/media/logo.png":          pic.String(),
		// 100 x 100 points, at the top left margin.
		"word/header1.xml": `<w:hdr xmlns:w="w" xmlns:r="r" xmlns:wp="wp" xmlns:a="a"><w:p><w:r><w:drawing><wp:inline>` +
			`<wp:extent cx="1270000" cy="1270000"/><a:blip r:embed="rId1"/></wp:inline></w:drawing></w:r></w:p></w:hdr>`,
	})
	b := img.Bounds()
	x, y := b.Dx()*122/595, b.Dy()*86/842
	if r, g, _, _ := img.At(x, y).RGBA(); r>>8 < 200 || g>>8 > 80 {
		t.Fatalf("pixel (%d,%d) is not red: the header picture is missing", x, y)
	}
}

// Odd values must not crash or hang the server.
func TestDOCXThumbnailSurvivesOddInput(t *testing.T) {
	cell := `<w:tc><w:tcPr><w:gridSpan w:val="999999999"/></w:tcPr><w:p><w:r><w:t>契約書 текст</w:t></w:r></w:p></w:tc>`
	docxThumb(t, `<w:p><w:pPr><w:pStyle w:val="Loop"/><w:ind w:left="-99999999" w:hanging="99999999"/><w:spacing w:line="NaN"/></w:pPr>`+
		`<w:r><w:rPr><w:sz w:val="99999999"/></w:rPr><w:t>Big</w:t></w:r></w:p>`+
		`<w:tbl><w:tr>`+cell+`</w:tr><w:tr/></w:tbl>`+
		`<w:sectPr><w:pgSz w:w="0" w:h="-5"/><w:pgMar w:left="999999" w:right="999999" w:top="Inf"/></w:sectPr>`,
		map[string]string{
			"word/styles.xml": `<w:styles xmlns:w="w"><w:style w:type="paragraph" w:styleId="Loop"><w:basedOn w:val="Loop"/></w:style></w:styles>`,
		})
}
