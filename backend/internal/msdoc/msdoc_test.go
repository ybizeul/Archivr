package msdoc

import (
	"encoding/binary"
	"strings"
	"testing"
	"unicode/utf16"
)

// buildOLE2 constructs a minimal valid v3 OLE2 Compound File containing the given streams.
// All streams are stored in regular 512-byte FAT sectors (miniStreamCutoff is set to 0,
// or streams are padded to >= 4096 bytes) so the test helper stays concise.
func buildOLE2(streams map[string][]byte) []byte {
	const sectorSize = 512

	type streamInfo struct {
		name        string
		data        []byte
		startSector uint32
		numSectors  int
	}
	var list []streamInfo
	// Sector 0 = FAT, Sector 1 = Directory, Sector 2+ = streams.
	nextSector := uint32(2)
	for name, data := range streams {
		n := (len(data) + sectorSize - 1) / sectorSize
		if n == 0 {
			n = 1
		}
		list = append(list, streamInfo{
			name:        name,
			data:        data,
			startSector: nextSector,
			numSectors:  n,
		})
		nextSector += uint32(n)
	}

	totalSectors := int(nextSector)
	buf := make([]byte, (totalSectors+1)*sectorSize)

	// Header (512 bytes)
	copy(buf[0:8], ole2Magic)
	binary.LittleEndian.PutUint16(buf[24:26], 0x003E) // minor version
	binary.LittleEndian.PutUint16(buf[26:28], 0x0003) // major version 3
	binary.LittleEndian.PutUint16(buf[28:30], 0xFFFE) // little-endian
	binary.LittleEndian.PutUint16(buf[30:32], 9)      // sectorShift = 512
	binary.LittleEndian.PutUint16(buf[32:34], 6)      // miniSectorShift = 64
	binary.LittleEndian.PutUint32(buf[44:48], 1)      // numFATSectors = 1
	binary.LittleEndian.PutUint32(buf[48:52], 1)      // firstDirSector = 1
	binary.LittleEndian.PutUint32(buf[56:60], 4096)   // miniStreamCutoff
	binary.LittleEndian.PutUint32(buf[60:64], endOfChain)
	binary.LittleEndian.PutUint32(buf[68:72], endOfChain)
	// DIFAT[0] = sector 0, rest = FREESECT
	binary.LittleEndian.PutUint32(buf[76:80], 0)
	for i := 1; i < 109; i++ {
		binary.LittleEndian.PutUint32(buf[76+i*4:76+i*4+4], freeSect)
	}

	// FAT at sector 0 (offset 512)
	fatOff := sectorSize
	for i := 0; i < sectorSize/4; i++ {
		binary.LittleEndian.PutUint32(buf[fatOff+i*4:], freeSect)
	}
	binary.LittleEndian.PutUint32(buf[fatOff+0*4:], 0xFFFFFFFD) // FATSECT
	binary.LittleEndian.PutUint32(buf[fatOff+1*4:], endOfChain) // Directory

	// Directory at sector 1 (offset 1024): entry 0 = Root Entry, entries 1..N = streams.
	writeDirEntry := func(idx int, name string, objType byte, start uint32, size uint32) {
		off := 2*sectorSize + idx*128
		u16 := utf16.Encode([]rune(name))
		for i, c := range u16 {
			binary.LittleEndian.PutUint16(buf[off+i*2:], c)
		}
		binary.LittleEndian.PutUint16(buf[off+64:off+66], uint16((len(u16)+1)*2))
		buf[off+66] = objType
		binary.LittleEndian.PutUint32(buf[off+116:off+120], start)
		binary.LittleEndian.PutUint32(buf[off+120:off+124], size)
	}
	writeDirEntry(0, "Root Entry", objRoot, endOfChain, 0)

	for idx, s := range list {
		writeDirEntry(idx+1, s.name, objStream, s.startSector, uint32(len(s.data)))
		for k := 0; k < s.numSectors; k++ {
			secID := s.startSector + uint32(k)
			next := uint32(endOfChain)
			if k+1 < s.numSectors {
				next = secID + 1
			}
			binary.LittleEndian.PutUint32(buf[fatOff+int(secID)*4:], next)
			dstOff := (int(secID) + 1) * sectorSize
			srcStart := k * sectorSize
			srcEnd := srcStart + sectorSize
			if srcEnd > len(s.data) {
				srcEnd = len(s.data)
			}
			copy(buf[dstOff:], s.data[srcStart:srcEnd])
		}
	}
	return buf
}

// buildDOC builds a minimal valid Word 97-2003 .doc file with the given text.
// When unicode is true, the text is stored as UTF-16LE; otherwise compressed CP1252.
func buildDOC(text string, unicode bool) []byte {
	const textOffset = 0x200
	var textBytes []byte
	var charCount uint32
	if unicode {
		u16 := utf16.Encode([]rune(text))
		charCount = uint32(len(u16))
		textBytes = make([]byte, len(u16)*2)
		for i, c := range u16 {
			binary.LittleEndian.PutUint16(textBytes[i*2:], c)
		}
	} else {
		textBytes = []byte(text)
		charCount = uint32(len(textBytes))
	}

	wordDoc := make([]byte, textOffset+len(textBytes))
	binary.LittleEndian.PutUint16(wordDoc[0:2], 0xA5EC)     // wIdent (Word 97-2003)
	binary.LittleEndian.PutUint16(wordDoc[10:12], 0x0200)   // fWhichTblStm = 1Table
	binary.LittleEndian.PutUint32(wordDoc[0x004C:], charCount)
	copy(wordDoc[textOffset:], textBytes)

	// Build Clx: 0x02 (Pcdt) + uint32 lcb (16 bytes for 1 piece: 2 CPs + 1 Pcd)
	clx := make([]byte, 1+4+16)
	clx[0] = 0x02
	binary.LittleEndian.PutUint32(clx[1:5], 16)
	binary.LittleEndian.PutUint32(clx[5:9], 0)
	binary.LittleEndian.PutUint32(clx[9:13], charCount)
	var fc uint32
	if unicode {
		fc = textOffset
	} else {
		fc = (textOffset * 2) | 0x40000000
	}
	binary.LittleEndian.PutUint32(clx[13+2:13+6], fc)

	binary.LittleEndian.PutUint32(wordDoc[0x01A2:], 0)
	binary.LittleEndian.PutUint32(wordDoc[0x01A6:], uint32(len(clx)))

	return buildOLE2(map[string][]byte{
		"WordDocument": wordDoc,
		"1Table":       clx,
	})
}

func TestIsDOC(t *testing.T) {
	doc := buildDOC("Hello world\r", false)
	if !IsDOC(doc) {
		t.Fatal("IsDOC(valid .doc) = false, want true")
	}

	// Non-Word OLE2 container (e.g. Excel .xls) must be rejected.
	xls := buildOLE2(map[string][]byte{
		"Workbook": []byte("not a word document"),
	})
	if IsDOC(xls) {
		t.Fatal("IsDOC(xls OLE2) = true, want false")
	}

	if IsDOC([]byte("%PDF-1.7")) {
		t.Fatal("IsDOC(pdf) = true, want false")
	}
}

func TestExtractTextCP1252AndUTF16(t *testing.T) {
	doc := buildDOC("Facture 2026\rMontant: 42 EUR\r", false)
	got, err := ExtractText(doc)
	if err != nil {
		t.Fatalf("ExtractText(cp1252): %v", err)
	}
	if !strings.Contains(got, "Facture 2026") || !strings.Contains(got, "Montant: 42 EUR") {
		t.Fatalf("unexpected text: %q", got)
	}

	docU := buildDOC("Déclaration d'impôts — 42 €\r\x13HYPERLINK \"https://example.com\"\x14Lien utile\x15\r", true)
	gotU, err := ExtractText(docU)
	if err != nil {
		t.Fatalf("ExtractText(utf16): %v", err)
	}
	if !strings.Contains(gotU, "Déclaration d'impôts — 42 €") {
		t.Fatalf("missing accented text: %q", gotU)
	}
	if strings.Contains(gotU, "HYPERLINK") || !strings.Contains(gotU, "Lien utile") {
		t.Fatalf("field code not cleaned properly: %q", gotU)
	}
}
