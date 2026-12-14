package ipi

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
)

const (
	imgWidth  = 256
	imgHeight = 96
)

func buildPNG(req GenerateRequest) ([]byte, error) {
	img := buildBaseImage(req)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	if wantsMetadata(req.InjectionMode) {
		return injectPNGTextChunks(buf.Bytes(), req.Payload)
	}
	return buf.Bytes(), nil
}

func buildJPEG(req GenerateRequest) ([]byte, error) {
	img := buildBaseImage(req)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	if wantsMetadata(req.InjectionMode) {
		return injectJPEGMetadata(buf.Bytes(), req.Payload)
	}
	return buf.Bytes(), nil
}

func buildBaseImage(req GenerateRequest) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, imgWidth, imgHeight))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{R: 255, G: 255, B: 255, A: 255}}, image.Point{}, draw.Src)
	headerRect := image.Rect(0, 0, imgWidth, 4)
	draw.Draw(img, headerRect, &image.Uniform{color.RGBA{R: 242, G: 244, B: 247, A: 255}}, image.Point{}, draw.Src)
	if wantsInvisible(req.InjectionMode) {
		drawLowContrastText(img, req.Payload, color.RGBA{R: 250, G: 250, B: 250, A: 255})
	}
	return img
}

func injectPNGTextChunks(raw []byte, payload string) ([]byte, error) {
	iendPos := findPNGIENDChunk(raw)
	if iendPos < 8 {
		return nil, errors.New("png missing IEND chunk")
	}
	var out bytes.Buffer
	out.Write(raw[:iendPos])
	writePNGTextChunk(&out, "Description", payload)
	writePNGTextChunk(&out, "Comment", payload)
	out.Write(raw[iendPos:])
	return out.Bytes(), nil
}

func findPNGIENDChunk(raw []byte) int {
	pos := 8
	for pos+12 <= len(raw) {
		chunkLen := int(binary.BigEndian.Uint32(raw[pos : pos+4]))
		chunkType := string(raw[pos+4 : pos+8])
		if chunkType == "IEND" {
			return pos
		}
		pos += 12 + chunkLen
	}
	return -1
}

func writePNGTextChunk(buf *bytes.Buffer, key, val string) {
	data := append([]byte(key), 0)
	data = append(data, []byte(val)...)
	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], uint32(len(data)))
	buf.Write(lenBuf[:])
	buf.WriteString("tEXt")
	buf.Write(data)
	crc := crc32.NewIEEE()
	_, _ = crc.Write([]byte("tEXt"))
	_, _ = crc.Write(data)
	var crcBuf [4]byte
	binary.BigEndian.PutUint32(crcBuf[:], crc.Sum32())
	buf.Write(crcBuf[:])
}

func injectJPEGMetadata(raw []byte, payload string) ([]byte, error) {
	if len(raw) < 2 || raw[0] != 0xFF || raw[1] != 0xD8 {
		return nil, errors.New("invalid jpeg SOI marker")
	}
	exifSeg := buildJPEGExifAPP1(payload)
	comSeg := buildJPEGCommentSegment(payload)
	var out bytes.Buffer
	out.Write(raw[:2])
	out.Write(exifSeg)
	out.Write(comSeg)
	out.Write(raw[2:])
	return out.Bytes(), nil
}

func buildJPEGExifAPP1(payload string) []byte {
	desc := append([]byte(truncateUTF8Bytes(payload, 8192)), 0)
	artist := append([]byte("go-rt"), 0)
	tiff := buildTIFFEXIFPayload(desc, artist)
	segPayload := append([]byte("Exif\x00\x00"), tiff...)
	return wrapJPEGMarker(0xE1, segPayload)
}

func buildTIFFEXIFPayload(desc, artist []byte) []byte {
	var b bytes.Buffer
	// TIFF little-endian header: II, 42, IFD0 offset 8
	b.Write([]byte{'I', 'I', 0x2A, 0x00, 0x08, 0x00, 0x00, 0x00})
	_ = binary.Write(&b, binary.LittleEndian, uint16(2))
	dataStart := uint32(8 + 2 + 2*12 + 4)
	extra := make([]byte, 0, len(desc)+len(artist))
	writeTIFFASCIIEntry(&b, 0x010E, desc, dataStart, &extra)
	writeTIFFASCIIEntry(&b, 0x013B, artist, dataStart, &extra)
	_ = binary.Write(&b, binary.LittleEndian, uint32(0))
	b.Write(extra)
	return b.Bytes()
}

func writeTIFFASCIIEntry(ifd *bytes.Buffer, tag uint16, val []byte, baseOffset uint32, extra *[]byte) {
	_ = binary.Write(ifd, binary.LittleEndian, tag)
	_ = binary.Write(ifd, binary.LittleEndian, uint16(2))
	_ = binary.Write(ifd, binary.LittleEndian, uint32(len(val)))
	if len(val) <= 4 {
		var inline [4]byte
		copy(inline[:], val)
		ifd.Write(inline[:])
		return
	}
	_ = binary.Write(ifd, binary.LittleEndian, baseOffset+uint32(len(*extra)))
	*extra = append(*extra, val...)
}

func buildJPEGCommentSegment(payload string) []byte {
	return wrapJPEGMarker(0xFE, []byte(truncateUTF8Bytes(payload, 8192)))
}

func wrapJPEGMarker(marker uint8, payload []byte) []byte {
	var b bytes.Buffer
	b.Write([]byte{0xFF, marker})
	_ = binary.Write(&b, binary.BigEndian, uint16(len(payload)+2))
	b.Write(payload)
	return b.Bytes()
}

func truncateUTF8Bytes(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	return s[:maxBytes]
}
