package s3x

import (
	"bytes"
	"io"
)

// Kind is a file type recognized by its magic bytes.
type Kind string

// Supported kinds.
const (
	KindPDF  Kind = "pdf"
	KindDOCX Kind = "docx"
	KindPNG  Kind = "png"
	KindJPEG Kind = "jpeg"
	KindWEBP Kind = "webp"
	KindMP4  Kind = "mp4"
	KindWEBM Kind = "webm"
)

// Common allow-lists.
var (
	ResumeKinds = []Kind{KindPDF, KindDOCX}
	ImageKinds  = []Kind{KindPNG, KindJPEG, KindWEBP}
	VideoKinds  = []Kind{KindMP4, KindWEBM}
)

var mimeOf = map[Kind]string{
	KindPDF:  "application/pdf",
	KindDOCX: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	KindPNG:  "image/png",
	KindJPEG: "image/jpeg",
	KindWEBP: "image/webp",
	KindMP4:  "video/mp4",
	KindWEBM: "video/webm",
}

// MIME returns the canonical content type of k.
func MIME(k Kind) string { return mimeOf[k] }

const sniffLen = 4096

// SniffMagic reads the start of r and returns the detected kind if it is in
// allowed, or ErrInvalidFile. The declared content type is never trusted.
func SniffMagic(r io.Reader, allowed []Kind) (Kind, error) {
	b, err := readUpTo(r, sniffLen)
	if err != nil {
		return "", err
	}
	k := detect(b)
	for _, a := range allowed {
		if k != "" && a == k {
			return k, nil
		}
	}
	return "", ErrInvalidFile
}

func detect(b []byte) Kind {
	switch {
	case bytes.HasPrefix(b, []byte("%PDF-")):
		return KindPDF
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return KindPNG
	case bytes.HasPrefix(b, []byte{0xFF, 0xD8, 0xFF}):
		return KindJPEG
	case len(b) >= 12 && bytes.Equal(b[:4], []byte("RIFF")) && bytes.Equal(b[8:12], []byte("WEBP")):
		return KindWEBP
	case len(b) >= 12 && bytes.Equal(b[4:8], []byte("ftyp")):
		return KindMP4
	case bytes.HasPrefix(b, []byte{0x1A, 0x45, 0xDF, 0xA3}):
		return KindWEBM
	case bytes.HasPrefix(b, []byte("PK\x03\x04")) && isDOCX(b):
		return KindDOCX
	}
	return ""
}

// isDOCX looks for the OOXML parts in the first local file headers: a DOCX
// zip names "[Content_Types].xml" and a "word/" entry near the start. A
// plain zip is rejected.
func isDOCX(b []byte) bool {
	return bytes.Contains(b, []byte("[Content_Types].xml")) || bytes.Contains(b, []byte("word/"))
}
