package preview

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif" // Word documents may embed GIF pictures.
	"image/jpeg"
	"io"
	"math"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// This file draws an approximation of the first page of a Word document. It follows the
// page size, margins, text styles, tables, pictures and the page header, which is enough to
// recognise a document at thumbnail size. It is not a layout engine: fonts are substituted,
// footers and text boxes are left out, and every list item gets a bullet.
//
// The thumbnail embedded in some files (docProps/thumbnail.jpeg) is not used. It can be
// stale, and generated documents often carry the one of the template they were made from.

const (
	mimeDOCX = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"

	docxOversample = 2           // the page is drawn this much larger, then scaled down
	docxMaxBlocks  = 300         // more paragraphs and tables than fit on one page
	docxMaxPart    = 64 << 20    // unpacked bytes read from one part of the file
	docxMaxPixels  = 50 << 20    // larger pictures are drawn as a grey box
	docxMaxNesting = 4           // tables inside tables
	docxFontScale  = 0.92        // the Go fonts are wider than the usual Word fonts
	docxCellPad    = 5.0         // points on the left and right of a table cell
	docxTabStop    = 36.0        // points between tab stops
	twip           = 1.0 / 20    // points
	emu            = 1.0 / 12700 // points
)

// node is a generic XML element. Names are matched without their namespace, which covers
// both the transitional and the strict variant of the format.
type node struct {
	XMLName xml.Name
	Attrs   []xml.Attr `xml:",any,attr"`
	Text    string     `xml:",chardata"`
	Kids    []node     `xml:",any"`
}

func (n *node) attr(name string) string {
	if n != nil {
		for _, a := range n.Attrs {
			if a.Name.Local == name {
				return a.Value
			}
		}
	}
	return ""
}

func (n *node) num(name string) (float64, bool) {
	v, err := strconv.ParseFloat(n.attr(name), 64)
	if err != nil || math.IsNaN(v) || math.Abs(v) > 1e9 {
		return 0, false
	}
	return v, true
}

func (n *node) child(name string) *node {
	if n != nil {
		for i := range n.Kids {
			if n.Kids[i].XMLName.Local == name {
				return &n.Kids[i]
			}
		}
	}
	return nil
}

// find returns the first descendant with the name.
func (n *node) find(name string) *node {
	if n == nil {
		return nil
	}
	for i := range n.Kids {
		k := &n.Kids[i]
		if k.XMLName.Local == name {
			return k
		}
		if f := k.find(name); f != nil {
			return f
		}
	}
	return nil
}

// on reads a toggle such as <w:b/> or <w:b w:val="0"/>.
func (n *node) on() bool {
	switch n.attr("val") {
	case "0", "false", "off", "none":
		return false
	}
	return true
}

// format holds the paragraph and text properties that are drawn. Lengths are in points.
type format struct {
	size               float64
	bold, italic, caps bool
	hidden             bool
	color              color.RGBA
	align              string
	before, after      float64
	line               float64 // multiple of the font's line height
	left, right, first float64
	fill               *color.RGBA
}

func (f *format) applyRun(rPr *node) {
	if rPr == nil {
		return
	}
	for i := range rPr.Kids {
		k := &rPr.Kids[i]
		switch k.XMLName.Local {
		case "sz":
			if v, ok := k.num("val"); ok {
				f.size = min(max(v/2, 2), 150)
			}
		case "b":
			f.bold = k.on()
		case "i":
			f.italic = k.on()
		case "caps", "smallCaps":
			f.caps = k.on()
		case "vanish":
			f.hidden = k.on()
		case "color":
			if c, ok := hexColor(k.attr("val")); ok {
				f.color = c
			} else {
				f.color = color.RGBA{A: 255}
			}
		}
	}
}

func (f *format) applyPara(pPr *node) {
	if pPr == nil {
		return
	}
	if jc := pPr.child("jc"); jc != nil {
		f.align = jc.attr("val")
	}
	if s := pPr.child("spacing"); s != nil {
		if v, ok := s.num("before"); ok {
			f.before = max(v*twip, 0)
		}
		if v, ok := s.num("after"); ok {
			f.after = max(v*twip, 0)
		}
		if v, ok := s.num("line"); ok {
			f.line = 1
			if rule := s.attr("lineRule"); rule == "" || rule == "auto" {
				f.line = min(max(v/240, 0.5), 5)
			}
		}
	}
	if ind := pPr.child("ind"); ind != nil {
		for _, name := range []string{"left", "start"} {
			if v, ok := ind.num(name); ok {
				f.left = v * twip
			}
		}
		for _, name := range []string{"right", "end"} {
			if v, ok := ind.num(name); ok {
				f.right = v * twip
			}
		}
		if v, ok := ind.num("firstLine"); ok {
			f.first = v * twip
		}
		if v, ok := ind.num("hanging"); ok {
			f.first = -v * twip
		}
	}
	if c, ok := hexColor(pPr.child("shd").attr("fill")); ok {
		f.fill = &c
	}
}

func hexColor(s string) (color.RGBA, bool) {
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil || len(s) != 6 {
		return color.RGBA{}, false
	}
	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}, true
}

// span is a piece of text in one format, or a picture.
type span struct {
	text    string
	format  format
	picture string // path inside the zip
	w, h    float64
}

// block is a paragraph, or a table when rows is set.
type block struct {
	format  format
	spans   []span
	rows    [][]cell
	borders bool
}

type cell struct {
	width  float64 // points, as declared; scaled so a row fits the space it has
	fill   *color.RGBA
	blocks []block
}

type docxPage struct {
	w, h                     float64
	top, right, bottom, left float64
	headerTop                float64
	header, body             []block
}

// docxReader turns the XML parts into blocks. It stops at the end of the first page when the
// document says where that is.
type docxReader struct {
	files    map[string]*zip.File
	styles   map[string]*node
	defaults format
	normal   string            // ID of the default paragraph style
	rels     map[string]string // relationship ID to path, for the part being read
	started  bool              // something visible was read
	done     bool              // the first page has ended
}

func (c *Cache) renderDOCX(src, dst string) error {
	zr, err := zip.OpenReader(src)
	if err != nil {
		return fmt.Errorf("open docx: %w", err)
	}
	defer zr.Close()
	r := &docxReader{files: map[string]*zip.File{}}
	for _, f := range zr.File {
		r.files[f.Name] = f
	}
	page, err := r.readPage()
	if err != nil {
		return fmt.Errorf("read docx: %w", err)
	}
	img, err := drawPage(page, r.files)
	if err != nil {
		return fmt.Errorf("draw docx: %w", err)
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

// readPart decodes a whole part. A part that is missing or broken gives nil: only the main
// document is required.
func (r *docxReader) readPart(name string) *node {
	f := r.files[name]
	if f == nil {
		return nil
	}
	rc, err := f.Open()
	if err != nil {
		return nil
	}
	defer rc.Close()
	var n node
	if err := xml.NewDecoder(io.LimitReader(rc, docxMaxPart)).Decode(&n); err != nil {
		return nil
	}
	return &n
}

// readRels reads the relationships of a part, which map IDs to pictures and headers.
func (r *docxReader) readRels(part string) map[string]string {
	rels := map[string]string{}
	n := r.readPart(path.Join(path.Dir(part), "_rels", path.Base(part)+".rels"))
	if n == nil {
		return rels
	}
	for i := range n.Kids {
		k := &n.Kids[i]
		if k.attr("TargetMode") == "External" {
			continue
		}
		target := k.attr("Target")
		if strings.HasPrefix(target, "/") {
			target = strings.TrimPrefix(target, "/")
		} else {
			target = path.Join(path.Dir(part), target)
		}
		rels[k.attr("Id")] = target
	}
	return rels
}

func (r *docxReader) readStyles() {
	r.styles = map[string]*node{}
	r.defaults = format{size: 10, line: 1, color: color.RGBA{A: 255}}
	n := r.readPart("word/styles.xml")
	if n == nil {
		return
	}
	defaults := n.child("docDefaults")
	r.defaults.applyPara(defaults.child("pPrDefault").child("pPr"))
	r.defaults.applyRun(defaults.child("rPrDefault").child("rPr"))
	for i := range n.Kids {
		s := &n.Kids[i]
		if s.XMLName.Local != "style" {
			continue
		}
		r.styles[s.attr("styleId")] = s
		if d := s.attr("default"); s.attr("type") == "paragraph" && (d == "1" || d == "true") {
			r.normal = s.attr("styleId")
		}
	}
}

// applyStyle applies a style on top of the styles it is based on.
func (r *docxReader) applyStyle(f *format, id string, depth int) {
	s := r.styles[id]
	if s == nil || depth > 10 {
		return
	}
	r.applyStyle(f, s.child("basedOn").attr("val"), depth+1)
	f.applyPara(s.child("pPr"))
	f.applyRun(s.child("rPr"))
}

func (r *docxReader) readPage() (*docxPage, error) {
	const part = "word/document.xml"
	f := r.files[part]
	if f == nil {
		return nil, errors.New("word/document.xml is missing")
	}
	r.readStyles()
	r.rels = r.readRels(part)
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	// Read the body one child at a time, so a long document is not held in memory. The first
	// section's properties can come after all of the text, so the scan goes on to find them.
	page := &docxPage{w: 595, h: 842, top: 72, right: 72, bottom: 72, left: 72, headerTop: 36}
	dec := xml.NewDecoder(io.LimitReader(rc, docxMaxPart))
	inBody := false
	var section *node
	for section == nil {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		if !inBody {
			inBody = start.Name.Local == "body"
			continue
		}
		full := r.done || len(page.body) >= docxMaxBlocks
		if full && start.Name.Local != "sectPr" {
			if err := dec.Skip(); err != nil {
				return nil, err
			}
			continue
		}
		var n node
		if err := dec.DecodeElement(&n, &start); err != nil {
			return nil, err
		}
		if n.XMLName.Local == "sectPr" {
			section = &n
			break
		}
		page.body = append(page.body, r.readBlock(&n, 0)...)
		if s := n.child("pPr").child("sectPr"); s != nil {
			// The first section ends here. What follows is nearly always a new page.
			section = s
		}
	}
	r.readSection(page, section)
	return page, nil
}

func (r *docxReader) readSection(page *docxPage, section *node) {
	if section == nil {
		return
	}
	size := section.child("pgSz")
	w, okW := size.num("w")
	h, okH := size.num("h")
	if w, h = w*twip, h*twip; okW && okH && w >= 72 && h >= 72 && w <= 3000 && h <= 3000 {
		page.w, page.h = w, h
	}
	margins := section.child("pgMar")
	for name, dst := range map[string]*float64{
		"top": &page.top, "right": &page.right, "bottom": &page.bottom, "left": &page.left, "header": &page.headerTop,
	} {
		if v, ok := margins.num(name); ok {
			*dst = min(math.Abs(v*twip), page.h/2)
		}
	}
	if page.left+page.right > page.w*0.9 {
		page.left, page.right = page.w*0.1, page.w*0.1
	}

	want := "default"
	if t := section.child("titlePg"); t != nil && t.on() {
		want = "first"
	}
	for i := range section.Kids {
		k := &section.Kids[i]
		if k.XMLName.Local != "headerReference" || k.attr("type") != want {
			continue
		}
		part := r.rels[k.attr("id")]
		n := r.readPart(part)
		if n == nil {
			return
		}
		r.rels = r.readRels(part)
		r.done, r.started = false, false
		for j := range n.Kids {
			page.header = append(page.header, r.readBlock(&n.Kids[j], 0)...)
		}
		return
	}
}

func (r *docxReader) readBlock(n *node, depth int) []block {
	if r.done {
		return nil
	}
	switch n.XMLName.Local {
	case "p":
		return []block{r.readPara(n)}
	case "tbl":
		if depth < docxMaxNesting {
			return []block{r.readTable(n, depth)}
		}
	case "sdt", "sdtContent", "ins", "customXml":
		var out []block
		for i := range n.Kids {
			out = append(out, r.readBlock(&n.Kids[i], depth)...)
		}
		return out
	}
	return nil
}

func (r *docxReader) readPara(n *node) block {
	pPr := n.child("pPr")
	f := r.defaults
	style := pPr.child("pStyle").attr("val")
	if r.styles[style] == nil {
		style = r.normal
	}
	r.applyStyle(&f, style, 0)
	f.applyPara(pPr)
	b := block{format: f}
	if brk := pPr.child("pageBreakBefore"); brk != nil && brk.on() && r.started {
		r.done = true
		return b
	}
	if num := pPr.child("numPr"); num != nil && num.child("numId").attr("val") != "0" {
		if b.format.left <= 0 {
			b.format.left, b.format.first = 36, -18
		}
		b.spans = append(b.spans, span{text: "•\t", format: f})
	}
	r.readRuns(n, &b)
	return b
}

func (r *docxReader) readRuns(n *node, b *block) {
	for i := range n.Kids {
		if r.done {
			return
		}
		k := &n.Kids[i]
		switch k.XMLName.Local {
		case "r":
			f := b.format
			r.applyStyle(&f, k.child("rPr").child("rStyle").attr("val"), 0)
			f.applyRun(k.child("rPr"))
			r.readRun(k, f, b)
		case "hyperlink", "ins", "moveTo", "smartTag", "sdt", "sdtContent", "fldSimple", "customXml":
			r.readRuns(k, b)
		}
	}
}

func (r *docxReader) readRun(n *node, f format, b *block) {
	add := func(text string) {
		if f.hidden || text == "" {
			return
		}
		if f.caps {
			text = strings.ToUpper(text)
		}
		b.spans = append(b.spans, span{text: text, format: f})
		if strings.TrimSpace(text) != "" {
			r.started = true
		}
	}
	for i := range n.Kids {
		k := &n.Kids[i]
		switch k.XMLName.Local {
		case "t":
			add(strings.NewReplacer("\n", " ", "\t", " ").Replace(k.Text))
		case "tab":
			add("\t")
		case "noBreakHyphen":
			add("-")
		case "cr":
			add("\n")
		case "br":
			if k.attr("type") != "page" {
				add("\n")
			} else if r.started {
				r.done = true
				return
			}
		case "lastRenderedPageBreak":
			// Word records where its pages ended when it last saved the file.
			if r.started {
				r.done = true
				return
			}
		case "drawing":
			r.readPicture(k, f, b)
		case "AlternateContent":
			if d := k.child("Choice").find("drawing"); d != nil {
				r.readPicture(d, f, b)
			}
		}
	}
}

func (r *docxReader) readPicture(n *node, f format, b *block) {
	// A picture behind the text is a background or watermark. It would push the text away.
	if behind := n.child("anchor").attr("behindDoc"); behind == "1" || behind == "true" {
		return
	}
	target := r.rels[n.find("blip").attr("embed")]
	extent := n.find("extent")
	w, okW := extent.num("cx")
	h, okH := extent.num("cy")
	if target == "" || !okW || !okH || w <= 0 || h <= 0 {
		return
	}
	b.spans = append(b.spans, span{picture: target, w: w * emu, h: h * emu, format: f})
	r.started = true
}

func (r *docxReader) readTable(n *node, depth int) block {
	props := n.child("tblPr")
	b := block{rows: [][]cell{}, borders: props.child("tblStyle") != nil}
	if style := r.styles[props.child("tblStyle").attr("val")]; style != nil {
		b.borders = hasBorders(style.child("tblPr").child("tblBorders"))
	}
	if own := props.child("tblBorders"); own != nil {
		b.borders = hasBorders(own)
	}
	var grid []float64
	if g := n.child("tblGrid"); g != nil {
		for i := range g.Kids {
			v, _ := g.Kids[i].num("w")
			grid = append(grid, max(v*twip, 0))
		}
	}
	for i := range n.Kids {
		tr := &n.Kids[i]
		if tr.XMLName.Local != "tr" {
			continue
		}
		if r.done {
			break
		}
		var row []cell
		col := 0
		for j := range tr.Kids {
			tc := &tr.Kids[j]
			if tc.XMLName.Local != "tc" {
				continue
			}
			tcPr := tc.child("tcPr")
			var c cell
			cols := 1
			if v, ok := tcPr.child("gridSpan").num("val"); ok {
				cols = int(min(max(v, 1), 63))
			}
			for ; cols > 0; cols-- {
				if col < len(grid) {
					c.width += grid[col]
				}
				col++
			}
			if c.width == 0 {
				v, _ := tcPr.child("tcW").num("w")
				c.width = max(v*twip, 0)
			}
			if fill, ok := hexColor(tcPr.child("shd").attr("fill")); ok {
				c.fill = &fill
			}
			for k := range tc.Kids {
				c.blocks = append(c.blocks, r.readBlock(&tc.Kids[k], depth+1)...)
			}
			row = append(row, c)
		}
		if len(row) > 0 {
			b.rows = append(b.rows, row)
		}
	}
	return b
}

func hasBorders(n *node) bool {
	if n == nil {
		return false
	}
	for i := range n.Kids {
		if v := n.Kids[i].attr("val"); v != "" && v != "nil" && v != "none" {
			return true
		}
	}
	return false
}

// docxFonts are the four parsed faces: regular, bold, italic, bold italic.
var docxFonts = sync.OnceValues(func() ([4]*opentype.Font, error) {
	var out [4]*opentype.Font
	for i, ttf := range [][]byte{goregular.TTF, gobold.TTF, goitalic.TTF, gobolditalic.TTF} {
		f, err := opentype.Parse(ttf)
		if err != nil {
			return out, err
		}
		out[i] = f
	}
	return out, nil
})

type faceKey struct {
	variant int
	size    float64
}

// painter draws blocks. All its coordinates are in pixels.
type painter struct {
	img      *image.RGBA
	scale    float64 // pixels per point
	files    map[string]*zip.File
	fonts    [4]*opentype.Font
	faces    map[faceKey]font.Face
	pictures map[string]image.Image // nil when a picture cannot be decoded
}

func drawPage(page *docxPage, files map[string]*zip.File) (image.Image, error) {
	fonts, err := docxFonts()
	if err != nil {
		return nil, err
	}
	scale := float64(Side*docxOversample) / max(page.w, page.h)
	img := image.NewRGBA(image.Rect(0, 0, int(math.Round(page.w*scale)), int(math.Round(page.h*scale))))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	p := &painter{
		img: img, scale: scale, files: files, fonts: fonts,
		faces: map[faceKey]font.Face{}, pictures: map[string]image.Image{},
	}
	left, width := page.left*scale, (page.w-page.left-page.right)*scale
	y := page.top * scale
	if len(page.header) > 0 {
		// A tall header pushes the text down, as it does in Word.
		y = max(y, p.blocks(page.header, left, page.headerTop*scale, width, true))
	}
	// Text stops at the bottom margin: clip there so no line is drawn into it.
	bottom := int((page.h - page.bottom) * scale)
	p.img = img.SubImage(image.Rect(0, 0, img.Bounds().Dx(), bottom)).(*image.RGBA)
	p.blocks(page.body, left, y, width, true)
	return img, nil
}

// blocks lays the blocks out from y down and returns where they end. With paint false it
// only measures.
func (p *painter) blocks(list []block, x, y, width float64, paint bool) float64 {
	gap := 0.0
	for i := range list {
		if paint && y > float64(p.img.Bounds().Max.Y) {
			break
		}
		b := &list[i]
		if b.rows != nil {
			y = p.table(b, x, y+gap, width, paint)
			gap = 0
			continue
		}
		// Word uses the larger of the space after one paragraph and before the next.
		y += max(gap, b.format.before*p.scale)
		y = p.para(b, x, y, width, paint)
		gap = b.format.after * p.scale
	}
	return y + gap
}

func (p *painter) table(b *block, x, y, width float64, paint bool) float64 {
	grey := color.RGBA{R: 150, G: 150, B: 150, A: 255}
	pad := docxCellPad * p.scale
	for _, row := range b.rows {
		if paint && y > float64(p.img.Bounds().Max.Y) {
			break
		}
		total := 0.0
		for _, c := range row {
			total += c.width * p.scale
		}
		shrink := 1.0
		if total > width {
			shrink = width / total
		}
		widths := make([]float64, len(row))
		height := 0.0
		for i, c := range row {
			widths[i] = c.width * p.scale * shrink
			if total == 0 {
				widths[i] = width / float64(len(row))
			}
			height = max(height, p.blocks(c.blocks, 0, 0, max(widths[i]-2*pad, 1), false))
		}
		if paint {
			cx := x
			for i, c := range row {
				if c.fill != nil {
					p.rect(cx, y, widths[i], height, *c.fill)
				}
				p.blocks(c.blocks, cx+pad, y, max(widths[i]-2*pad, 1), true)
				if b.borders {
					p.rect(cx, y, widths[i], 1, grey)
					p.rect(cx, y+height, widths[i], 1, grey)
					p.rect(cx, y, 1, height, grey)
					p.rect(cx+widths[i], y, 1, height, grey)
				}
				cx += widths[i]
			}
		}
		y += height
	}
	return y
}

// piece is a word, a run of spaces or a picture placed on a line.
type piece struct {
	text    string
	face    font.Face
	color   color.RGBA
	picture string
	x, w, h float64
}

type textLine struct {
	pieces          []piece
	width           float64 // without trailing spaces
	ascent, descent float64
}

func (p *painter) para(b *block, x, y, width float64, paint bool) float64 {
	f := &b.format
	left := min(max(f.left*p.scale, 0), width*0.8)
	avail := max(width-left-max(f.right*p.scale, 0), width*0.1)
	lines := p.lines(b, left, avail)
	if paint && f.fill != nil {
		height := 0.0
		for _, l := range lines {
			height += (l.ascent + l.descent) * f.line
		}
		p.rect(x+left, y, avail, height, *f.fill)
	}
	for _, l := range lines {
		height := (l.ascent + l.descent) * f.line
		if paint {
			shift := 0.0
			switch f.align {
			case "center":
				shift = max((avail-l.width)/2, 0)
			case "right", "end":
				shift = max(avail-l.width, 0)
			}
			base := y + l.ascent + (height-l.ascent-l.descent)/2
			for _, pc := range l.pieces {
				p.piece(pc, x+left+shift, base)
			}
		}
		y += height
	}
	return y
}

// lines breaks a paragraph into lines. Positions are relative to the left indent.
func (p *painter) lines(b *block, left, avail float64) []textLine {
	var out []textLine
	cur := textLine{}
	pen := max(b.format.first*p.scale, -left)
	base := p.face(b.format).Metrics()
	flush := func() {
		if cur.ascent == 0 && cur.descent == 0 {
			cur.ascent, cur.descent = px(base.Ascent), px(base.Descent)
		}
		out = append(out, cur)
		cur, pen = textLine{}, 0
	}
	place := func(pc piece, ascent, descent float64) {
		pc.x = pen
		pen += pc.w
		cur.pieces = append(cur.pieces, pc)
		cur.ascent, cur.descent = max(cur.ascent, ascent), max(cur.descent, descent)
		cur.width = pen
	}
	for _, s := range b.spans {
		if s.picture != "" {
			w, h := s.w*p.scale, s.h*p.scale
			if w > avail {
				w, h = avail, h*avail/w
			}
			if pen > 0 && pen+w > avail {
				flush()
			}
			place(piece{picture: s.picture, w: w, h: h}, h, 0)
			continue
		}
		face := p.face(s.format)
		m := face.Metrics()
		for _, word := range splitWords(s.text) {
			switch {
			case word == "\n":
				flush()
			case word == "\t":
				stop := docxTabStop * p.scale
				if pen < 0 {
					pen = 0 // a hanging indent: the tab goes to the indent
				} else {
					pen = (math.Floor(pen/stop) + 1) * stop
				}
			case strings.TrimSpace(word) == "":
				pen += p.measure(face, word)
			default:
				w := p.measure(face, word)
				if pen > 0 && pen+w > avail {
					flush()
				}
				place(piece{text: word, face: face, color: s.format.color, w: w}, px(m.Ascent), px(m.Descent))
			}
		}
	}
	flush()
	return out
}

// splitWords cuts text into words, runs of spaces, tabs and line breaks. Scripts written
// without spaces are cut after every character, so they wrap too.
func splitWords(s string) []string {
	var out []string
	start := 0
	kind := func(r rune) int {
		switch {
		case r == '\n' || r == '\t' || unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Thai):
			return 0 // always on its own
		case r == ' ':
			return 1
		}
		return 2
	}
	prev := -1
	for i, r := range s {
		k := kind(r)
		if i > 0 && (k == 0 || k != prev) {
			out = append(out, s[start:i])
			start = i
		}
		prev = k
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}

func px(v fixed.Int26_6) float64 { return float64(v) / 64 }

func (p *painter) face(f format) font.Face {
	key := faceKey{size: math.Round(f.size*docxFontScale*p.scale*4) / 4}
	if f.bold {
		key.variant |= 1
	}
	if f.italic {
		key.variant |= 2
	}
	if face, ok := p.faces[key]; ok {
		return face
	}
	// NewFace only fails on invalid options, and these are constant apart from the size.
	face, err := opentype.NewFace(p.fonts[key.variant], &opentype.FaceOptions{Size: key.size, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		panic(err)
	}
	p.faces[key] = face
	return face
}

// advance returns the width of a character and whether the font has it. A character the font
// lacks, such as Chinese, is one em wide and drawn as a grey block.
func advance(face font.Face, r rune) (fixed.Int26_6, bool) {
	if a, ok := face.GlyphAdvance(r); ok {
		return a, true
	}
	return face.Metrics().Ascent, false
}

func (p *painter) measure(face font.Face, s string) float64 {
	var w fixed.Int26_6
	for _, r := range s {
		a, _ := advance(face, r)
		w += a
	}
	return px(w)
}

func (p *painter) piece(pc piece, x, base float64) {
	x += pc.x
	if pc.picture != "" {
		box := image.Rect(int(x), int(base-pc.h), int(x+pc.w), int(base))
		if pic := p.picture(pc.picture); pic != nil {
			draw.ApproxBiLinear.Scale(p.img, box, pic, pic.Bounds(), draw.Over, nil)
		} else {
			p.rect(x, base-pc.h, pc.w, pc.h, color.RGBA{R: 225, G: 225, B: 225, A: 255})
		}
		return
	}
	d := font.Drawer{
		Dst: p.img, Src: image.NewUniform(pc.color), Face: pc.face,
		Dot: fixed.Point26_6{X: fixed.Int26_6(x * 64), Y: fixed.Int26_6(base * 64)},
	}
	for _, r := range pc.text {
		a, ok := advance(pc.face, r)
		if ok {
			d.DrawString(string(r))
			continue
		}
		if unicode.IsPrint(r) {
			w := px(a)
			p.rect(px(d.Dot.X)+w*0.1, base-w*0.8, w*0.8, w*0.8, color.RGBA{R: 170, G: 170, B: 170, A: 255})
		}
		d.Dot.X += a
	}
}

func (p *painter) rect(x, y, w, h float64, c color.RGBA) {
	r := image.Rect(int(x), int(y), int(math.Ceil(x+w)), int(math.Ceil(y+h)))
	draw.Draw(p.img, r, image.NewUniform(c), image.Point{}, draw.Src)
}

func (p *painter) picture(name string) image.Image {
	if pic, ok := p.pictures[name]; ok {
		return pic
	}
	pic := decodePicture(p.files[name])
	p.pictures[name] = pic
	return pic
}

// decodePicture returns nil for formats Go cannot read, such as EMF, and for huge pictures.
func decodePicture(f *zip.File) image.Image {
	if f == nil {
		return nil
	}
	rc, err := f.Open()
	if err != nil {
		return nil
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, docxMaxPart))
	if err != nil {
		return nil
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > docxMaxPixels/cfg.Height {
		return nil
	}
	pic, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	return pic
}
