package preview

import (
	"fmt"
	"image/color"
	"image/jpeg"
	"os"
	"strings"

	"github.com/archivr/backend/internal/msdoc"
)

const mimeDOC = msdoc.MIME

// renderDOC renders the first page of a legacy Word (.doc) document's text onto an A4 page.
func (c *Cache) renderDOC(src, dst string) error {
	text, err := msdoc.ExtractTextFile(src)
	if err != nil {
		return fmt.Errorf("read doc: %w", err)
	}
	page := &docxPage{w: 595, h: 842, top: 72, right: 72, bottom: 72, left: 72, headerTop: 36}
	base := format{size: 10, line: 1.15, after: 6, color: color.RGBA{A: 255}}
	for _, line := range strings.Split(text, "\n") {
		if len(page.body) >= docxMaxBlocks {
			break
		}
		page.body = append(page.body, block{
			format: base,
			spans:  []span{{text: line, format: base}},
		})
	}
	img, err := drawPage(page, nil)
	if err != nil {
		return fmt.Errorf("draw doc: %w", err)
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if err := jpeg.Encode(out, fit(img, Side), &jpeg.Options{Quality: 85}); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
