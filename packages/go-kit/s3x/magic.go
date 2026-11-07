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
	case len(b) >= 12 && bytes.Equal(b[4:8], []byte("ftyp")) && isMP4Brand(b[8:12]):
		return KindMP4
	case bytes.HasPrefix(b, []byte{0x1A, 0x45, 0xDF, 0xA3}):
		return KindWEBM
	case bytes.HasPrefix(b, []byte("PK\x03\x04")) && isDOCX(b):
		return KindDOCX
	}
	return ""
}

// isDOCX accepts an OOXML zip whose leading entries name the Word main
// part and no Excel/PowerPoint part. Only the first sniffLen bytes are
// available, so this is a heuristic on the local file headers.
func isDOCX(b []byte) bool {
	return bytes.Contains(b, []byte("[Content_Types].xml")) &&
		bytes.Contains(b, []byte("word/")) &&
		!bytes.Contains(b, []byte("xl/")) &&
		!bytes.Contains(b, []byte("ppt/")) &&
		!bytes.Contains(b, []byte("vbaProject.bin"))
}

// mp4Brands are ISO-BMFF major brands of MP4 video. HEIC/AVIF images and
// QuickTime (qt) share the ftyp box but are not accepted as video.
var mp4Brands = map[string]bool{
	"isom": true, "iso2": true, "iso4": true, "iso5": true, "iso6": true,
	"mp41": true, "mp42": true, "avc1": true, "dash": true, "M4V ": true, "mmp4": true,
}

func isMP4Brand(brand []byte) bool { return mp4Brands[string(brand)] }
