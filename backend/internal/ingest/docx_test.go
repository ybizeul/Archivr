package ingest

import (
	"archive/zip"
	"bytes"
	"testing"
)

func makeZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	return buf.Bytes()
}

func TestSniffDOCX(t *testing.T) {
	docx := makeZip(t, map[string]string{
		"[Content_Types].xml": `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`,
		"word/document.xml":   `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body/></w:document>`,
	})
	mime, reason := SniffMIME(docx)
	if mime != mimeDOCX || reason != "" {
		t.Fatalf("SniffMIME(docx) = (%q, %q), want (%q, %q)", mime, reason, mimeDOCX, "")
	}

	plainZip := makeZip(t, map[string]string{
		"hello.txt": "not a docx",
	})
	if mime, _ := SniffMIME(plainZip); mime != "" {
		t.Fatalf("SniffMIME(plain zip) = %q, want empty", mime)
	}
}
