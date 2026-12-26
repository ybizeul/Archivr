// Package msdoc identifies and extracts text from legacy Microsoft Word 97–2003
// binary documents (.doc, OLE2 Compound File Binary Format, application/msword).
package msdoc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode/utf16"
)

// MIME is the standard MIME type for legacy Word (.doc) files.
const MIME = "application/msword"

var ole2Magic = []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}

const (
	endOfChain = 0xFFFFFFFE
	freeSect   = 0xFFFFFFFF

	objStorage = 1
	objStream  = 2
	objRoot    = 5

	maxChainSectors = 1 << 20 // guard against cyclic FAT chains
)

// IsDOC reports whether data is an OLE2 Compound File containing a WordDocument stream.
func IsDOC(data []byte) bool {
	if !bytes.HasPrefix(data, ole2Magic) {
		return false
	}
	cf, err := parseCFBF(data)
	if err != nil {
		return false
	}
	_, ok := cf.findStream("WordDocument")
	return ok
}

// ExtractTextFile reads a .doc file from disk and extracts its plain text.
func ExtractTextFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read doc: %w", err)
	}
	return ExtractText(data)
}

// ExtractText extracts plain text from a legacy Word (.doc) binary document.
func ExtractText(data []byte) (string, error) {
	if !bytes.HasPrefix(data, ole2Magic) {
		return "", errors.New("not an OLE2 compound file")
	}
	cf, err := parseCFBF(data)
	if err != nil {
		return "", fmt.Errorf("parse doc container: %w", err)
	}
	wordDoc, err := cf.readStream("WordDocument")
	if err != nil {
		return "", fmt.Errorf("read WordDocument stream: %w", err)
	}
	// FIB needs at least 0x1AA (426) bytes to contain fcClx and lcbClx.
	if len(wordDoc) < 0x1AA {
		return "", errors.New("WordDocument stream too short")
	}
	wIdent := binary.LittleEndian.Uint16(wordDoc[0:2])
	if wIdent != 0xA5EC {
		return "", fmt.Errorf("unsupported Word binary format (0x%04X)", wIdent)
	}
	flags := binary.LittleEndian.Uint16(wordDoc[10:12])
	if flags&0x0100 != 0 {
		return "", errors.New("encrypted Word document")
	}

	tableName := "0Table"
	if flags&0x0200 != 0 {
		tableName = "1Table"
	}
	tableStream, err := cf.readStream(tableName)
	if err != nil {
		return "", fmt.Errorf("read %s stream: %w", tableName, err)
	}

	fcClx := binary.LittleEndian.Uint32(wordDoc[0x01A2:0x01A6])
	lcbClx := binary.LittleEndian.Uint32(wordDoc[0x01A6:0x01AA])
	if lcbClx == 0 || uint64(fcClx)+uint64(lcbClx) > uint64(len(tableStream)) {
		return "", errors.New("invalid Clx range in table stream")
	}
	clx := tableStream[fcClx : fcClx+lcbClx]

	raw, err := readPieces(wordDoc, clx)
	if err != nil {
		return "", err
	}
	return cleanWordText(raw), nil
}

// readPieces parses the Clx structure (optional Prc records followed by Pcdt/PlcPcd)
// and reconstructs the document's character stream from wordDoc.
func readPieces(wordDoc, clx []byte) (string, error) {
	pos := 0
	for pos < len(clx) && clx[pos] == 0x01 {
		if pos+3 > len(clx) {
			return "", errors.New("truncated Prc in Clx")
		}
		cbGrpprl := int(binary.LittleEndian.Uint16(clx[pos+1 : pos+3]))
		pos += 3 + cbGrpprl
	}
	if pos+5 > len(clx) || clx[pos] != 0x02 {
		return "", errors.New("missing Pcdt in Clx")
	}
	lcb := int(binary.LittleEndian.Uint32(clx[pos+1 : pos+5]))
	pos += 5
	if lcb < 4 || pos+lcb > len(clx) {
		return "", errors.New("invalid PlcPcd length")
	}
	plc := clx[pos : pos+lcb]
	if (lcb-4)%12 != 0 {
		return "", errors.New("malformed PlcPcd size")
	}
	n := (lcb - 4) / 12
	if n == 0 {
		return "", nil
	}

	var out strings.Builder
	pcdBase := (n + 1) * 4
	for i := 0; i < n; i++ {
		cpStart := binary.LittleEndian.Uint32(plc[i*4 : i*4+4])
		cpEnd := binary.LittleEndian.Uint32(plc[(i+1)*4 : (i+1)*4+4])
		if cpEnd <= cpStart {
			continue
		}
		charCount := uint64(cpEnd - cpStart)
		fc := binary.LittleEndian.Uint32(plc[pcdBase+i*8+2 : pcdBase+i*8+6])
		compressed := fc&0x40000000 != 0
		offset := uint64(fc & 0x3FFFFFFF)

		if compressed {
			byteOff := offset / 2
			if byteOff >= uint64(len(wordDoc)) {
				continue
			}
			end := byteOff + charCount
			if end > uint64(len(wordDoc)) {
				end = uint64(len(wordDoc))
			}
			decodeCP1252(&out, wordDoc[byteOff:end])
		} else {
			if offset >= uint64(len(wordDoc)) {
				continue
			}
			end := offset + charCount*2
			if end > uint64(len(wordDoc)) {
				end = uint64(len(wordDoc))
			}
			decodeUTF16LE(&out, wordDoc[offset:end])
		}
	}
	return out.String(), nil
}

// cleanWordText normalises Word binary control characters into readable plain text.
func cleanWordText(raw string) string {
	var b strings.Builder
	b.Grow(len(raw))

	// Word fields use 0x13 (begin), 0x14 (separator), 0x15 (end).
	// Text between 0x13 and 0x14 is field instructions (e.g. HYPERLINK "...");
	// text between 0x14 and 0x15 is the displayed result.
	var fieldStack []bool // true = inside instruction (skip), false = inside result (keep)
	runes := []rune(raw)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		switch r {
		case 0x13:
			fieldStack = append(fieldStack, true)
			continue
		case 0x14:
			if len(fieldStack) > 0 {
				fieldStack[len(fieldStack)-1] = false
			}
			continue
		case 0x15:
			if len(fieldStack) > 0 {
				fieldStack = fieldStack[:len(fieldStack)-1]
			}
			continue
		}
		if len(fieldStack) > 0 && fieldStack[len(fieldStack)-1] {
			continue
		}
		switch r {
		case '\r', 0x0B, 0x0C:
			b.WriteByte('\n')
		case 0x07:
			// End of table cell; two in a row marks end of row.
			if i+1 < len(runes) && runes[i+1] == 0x07 {
				b.WriteByte('\n')
				i++
			} else {
				b.WriteByte('\t')
			}
		case '\t', '\n':
			b.WriteRune(r)
		default:
			if r >= 0x20 && r != 0x7F {
				b.WriteRune(r)
			}
		}
	}

	var lines []string
	for _, line := range strings.Split(b.String(), "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	return strings.Join(lines, "\n")
}

// cp1252High maps Windows-1252 bytes 0x80..0x9F to Unicode runes.
var cp1252High = [32]rune{
	0x20AC, 0x0081, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0x008D, 0x017D, 0x008F,
	0x0090, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
	0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0x009D, 0x017E, 0x0178,
}

func decodeCP1252(w *strings.Builder, b []byte) {
	for _, c := range b {
		if c >= 0x80 && c <= 0x9F {
			w.WriteRune(cp1252High[c-0x80])
		} else {
			w.WriteRune(rune(c))
		}
	}
}

func decodeUTF16LE(w *strings.Builder, b []byte) {
	n := len(b) / 2
	u16 := make([]uint16, n)
	for i := 0; i < n; i++ {
		u16[i] = binary.LittleEndian.Uint16(b[i*2 : i*2+2])
	}
	for _, r := range utf16.Decode(u16) {
		w.WriteRune(r)
	}
}

// cfbf is a minimal read-only OLE2 Compound File Binary Format reader.
type cfbf struct {
	data             []byte
	sectorSize       int
	miniSectorSize   int
	miniStreamCutoff uint32
	fat              []uint32
	miniFAT          []uint32
	miniStream       []byte
	entries          []dirEntry
}

type dirEntry struct {
	name        string
	objType     byte
	startSector uint32
	size        uint64
}

func parseCFBF(data []byte) (*cfbf, error) {
	if len(data) < 512 {
		return nil, errors.New("file shorter than OLE2 header")
	}
	sectorShift := binary.LittleEndian.Uint16(data[30:32])
	if sectorShift != 9 && sectorShift != 12 {
		return nil, fmt.Errorf("unsupported sector shift %d", sectorShift)
	}
	miniShift := binary.LittleEndian.Uint16(data[32:34])
	if miniShift == 0 || miniShift >= sectorShift {
		miniShift = 6
	}

	cf := &cfbf{
		data:             data,
		sectorSize:       1 << sectorShift,
		miniSectorSize:   1 << miniShift,
		miniStreamCutoff: binary.LittleEndian.Uint32(data[56:60]),
	}
	if cf.miniStreamCutoff == 0 {
		cf.miniStreamCutoff = 4096
	}

	// Collect FAT sector IDs from the 109 DIFAT entries in the header, plus any DIFAT chain.
	var fatSectors []uint32
	for i := 0; i < 109; i++ {
		s := binary.LittleEndian.Uint32(data[76+i*4 : 76+i*4+4])
		if s == freeSect || s == endOfChain {
			continue
		}
		fatSectors = append(fatSectors, s)
	}
	firstDIFAT := binary.LittleEndian.Uint32(data[68:72])
	numDIFAT := binary.LittleEndian.Uint32(data[72:76])
	difatSect := firstDIFAT
	for i := uint32(0); i < numDIFAT && difatSect != endOfChain && difatSect != freeSect; i++ {
		sec, err := cf.sector(difatSect)
		if err != nil {
			break
		}
		entriesPerSect := cf.sectorSize/4 - 1
		for j := 0; j < entriesPerSect; j++ {
			s := binary.LittleEndian.Uint32(sec[j*4 : j*4+4])
			if s == freeSect || s == endOfChain {
				continue
			}
			fatSectors = append(fatSectors, s)
		}
		difatSect = binary.LittleEndian.Uint32(sec[entriesPerSect*4 : entriesPerSect*4+4])
	}

	// Build FAT table.
	entriesPerFAT := cf.sectorSize / 4
	cf.fat = make([]uint32, 0, len(fatSectors)*entriesPerFAT)
	for _, fs := range fatSectors {
		sec, err := cf.sector(fs)
		if err != nil {
			return nil, fmt.Errorf("read FAT sector %d: %w", fs, err)
		}
		for i := 0; i < entriesPerFAT; i++ {
			cf.fat = append(cf.fat, binary.LittleEndian.Uint32(sec[i*4:i*4+4]))
		}
	}

	// Read directory stream.
	firstDir := binary.LittleEndian.Uint32(data[48:52])
	dirBytes, err := cf.readFATChain(firstDir, 0)
	if err != nil {
		return nil, fmt.Errorf("read directory: %w", err)
	}
	isV4 := sectorShift == 12
	for off := 0; off+128 <= len(dirBytes); off += 128 {
		raw := dirBytes[off : off+128]
		objType := raw[66]
		if objType != objStorage && objType != objStream && objType != objRoot {
			continue
		}
		nameLen := int(binary.LittleEndian.Uint16(raw[64:66]))
		if nameLen > 64 {
			nameLen = 64
		}
		if nameLen >= 2 {
			nameLen -= 2 // strip trailing UTF-16 NUL
		}
		var nameBuf strings.Builder
		decodeUTF16LE(&nameBuf, raw[:nameLen])

		var size uint64
		if isV4 {
			size = binary.LittleEndian.Uint64(raw[120:128])
		} else {
			size = uint64(binary.LittleEndian.Uint32(raw[120:124]))
		}
		cf.entries = append(cf.entries, dirEntry{
			name:        nameBuf.String(),
			objType:     objType,
			startSector: binary.LittleEndian.Uint32(raw[116:120]),
			size:        size,
		})
	}

	// Read mini-FAT and mini-stream (stored in Root Entry) if present.
	firstMiniFAT := binary.LittleEndian.Uint32(data[60:64])
	numMiniFAT := binary.LittleEndian.Uint32(data[64:68])
	if numMiniFAT > 0 && firstMiniFAT != endOfChain && firstMiniFAT != freeSect {
		if mfBytes, err := cf.readFATChain(firstMiniFAT, 0); err == nil {
			for i := 0; i+4 <= len(mfBytes); i += 4 {
				cf.miniFAT = append(cf.miniFAT, binary.LittleEndian.Uint32(mfBytes[i:i+4]))
			}
		}
	}
	for _, e := range cf.entries {
		if e.objType == objRoot && e.size > 0 && e.startSector != endOfChain && e.startSector != freeSect {
			if ms, err := cf.readFATChain(e.startSector, e.size); err == nil {
				cf.miniStream = ms
			}
			break
		}
	}

	return cf, nil
}

func (cf *cfbf) sector(id uint32) ([]byte, error) {
	off := (uint64(id) + 1) * uint64(cf.sectorSize)
	if off+uint64(cf.sectorSize) > uint64(len(cf.data)) {
		return nil, fmt.Errorf("sector %d out of bounds", id)
	}
	return cf.data[off : off+uint64(cf.sectorSize)], nil
}

func (cf *cfbf) readFATChain(start uint32, maxBytes uint64) ([]byte, error) {
	var out bytes.Buffer
	cur := start
	for steps := 0; cur != endOfChain && cur != freeSect; steps++ {
		if steps >= maxChainSectors {
			return nil, errors.New("FAT chain cycle detected")
		}
		sec, err := cf.sector(cur)
		if err != nil {
			return nil, err
		}
		out.Write(sec)
		if maxBytes > 0 && uint64(out.Len()) >= maxBytes {
			return out.Bytes()[:maxBytes], nil
		}
		if int(cur) >= len(cf.fat) {
			break
		}
		cur = cf.fat[cur]
	}
	b := out.Bytes()
	if maxBytes > 0 && uint64(len(b)) > maxBytes {
		b = b[:maxBytes]
	}
	return b, nil
}

func (cf *cfbf) readMiniChain(start uint32, maxBytes uint64) ([]byte, error) {
	var out bytes.Buffer
	cur := start
	for steps := 0; cur != endOfChain && cur != freeSect; steps++ {
		if steps >= maxChainSectors {
			return nil, errors.New("mini-FAT chain cycle detected")
		}
		off := uint64(cur) * uint64(cf.miniSectorSize)
		if off+uint64(cf.miniSectorSize) > uint64(len(cf.miniStream)) {
			return nil, fmt.Errorf("mini-sector %d out of bounds", cur)
		}
		out.Write(cf.miniStream[off : off+uint64(cf.miniSectorSize)])
		if maxBytes > 0 && uint64(out.Len()) >= maxBytes {
			return out.Bytes()[:maxBytes], nil
		}
		if int(cur) >= len(cf.miniFAT) {
			break
		}
		cur = cf.miniFAT[cur]
	}
	b := out.Bytes()
	if maxBytes > 0 && uint64(len(b)) > maxBytes {
		b = b[:maxBytes]
	}
	return b, nil
}

func (cf *cfbf) findStream(name string) (dirEntry, bool) {
	for _, e := range cf.entries {
		if e.objType == objStream && e.name == name {
			return e, true
		}
	}
	return dirEntry{}, false
}

func (cf *cfbf) readStream(name string) ([]byte, error) {
	e, ok := cf.findStream(name)
	if !ok {
		return nil, fmt.Errorf("stream %q not found", name)
	}
	if e.size == 0 {
		return nil, nil
	}
	if e.size < uint64(cf.miniStreamCutoff) && len(cf.miniStream) > 0 {
		return cf.readMiniChain(e.startSector, e.size)
	}
	return cf.readFATChain(e.startSector, e.size)
}
