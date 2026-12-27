// Package fonts embeds JetBrains Mono and prepares it for each renderer.
package fonts

import (
	"bytes"
	"compress/zlib"
	_ "embed"
	"encoding/binary"
	"fmt"
	"maps"
	"math/bits"
	"slices"
	"sync"

	tfont "github.com/tdewolff/font"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

var (
	//go:embed JetBrainsMono-Regular.ttf
	regularTTF []byte
	//go:embed JetBrainsMono-Bold.ttf
	boldTTF []byte

	parseOnce sync.Once
	regular   *opentype.Font
	bold      *opentype.Font
	parseErr  error
)

type faceKey struct {
	size float64
	bold bool
}

func parsed() error {
	parseOnce.Do(func() {
		if regular, parseErr = opentype.Parse(regularTTF); parseErr != nil {
			return
		}
		bold, parseErr = opentype.Parse(boldTTF)
	})
	return parseErr
}

// Faces belongs to one render. Raster faces keep mutable glyph buffers.
type Faces map[faceKey]font.Face

// Face returns a cached raster face at the given pixel size.
func (faces Faces) Face(size float64, isBold bool) (font.Face, error) {
	if err := parsed(); err != nil {
		return nil, err
	}
	key := faceKey{size, isBold}
	if face, ok := faces[key]; ok {
		return face, nil
	}
	source := regular
	if isBold {
		source = bold
	}
	face, err := opentype.NewFace(source, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return nil, err
	}
	faces[key] = face
	return face, nil
}

// WOFF returns a WOFF 1.0 font containing only the glyphs needed for text.
func WOFF(text string, isBold bool) ([]byte, error) {
	data := regularTTF
	if isBold {
		data = boldTTF
	}
	sfnt, err := tfont.ParseSFNT(data, 0)
	if err != nil {
		return nil, err
	}
	seen := map[uint16]bool{0: true}
	ids := []uint16{0}
	// The SVG renderer writes spaces as U+00A0.
	for _, r := range text + "\u00a0" {
		id := sfnt.GlyphIndex(r)
		if id == 0 && r != ' ' {
			return nil, fmt.Errorf("JetBrains Mono has no glyph for %q", r)
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	subset, err := sfnt.Subset(ids, tfont.SubsetOptions{Tables: tfont.KeepMinTables})
	if err != nil {
		return nil, err
	}
	return wrapWOFF(subset.Tables)
}

func checksum(data []byte) uint32 {
	var sum uint32
	for i := 0; i < len(data); i += 4 {
		var word [4]byte
		copy(word[:], data[i:])
		sum += binary.BigEndian.Uint32(word[:])
	}
	return sum
}

// Serialize the subset tables directly. SFNT.Write reads the clock to
// replace the original modification date, which we need to preserve.
func wrapWOFF(tables map[string][]byte) ([]byte, error) {
	tags := slices.Sorted(maps.Keys(tables))
	numTables := len(tags)
	head := bytes.Clone(tables["head"])
	if len(head) < 36 {
		return nil, fmt.Errorf("head table too short")
	}
	clear(head[8:12])
	tables["head"] = head

	// Compute checkSumAdjustment over the reconstructed TrueType directory
	// and uncompressed tables before compressing the head table.
	pad4 := func(n int) int { return (n + 3) &^ 3 }
	sfnt := make([]byte, 12+16*numTables)
	selector := bits.Len(uint(numTables)) - 1
	searchRange := 16 << selector
	binary.BigEndian.PutUint32(sfnt, 0x00010000)
	binary.BigEndian.PutUint16(sfnt[4:], uint16(numTables))
	binary.BigEndian.PutUint16(sfnt[6:], uint16(searchRange))
	binary.BigEndian.PutUint16(sfnt[8:], uint16(selector))
	binary.BigEndian.PutUint16(sfnt[10:], uint16(16*numTables-searchRange))
	totalSFNT := len(sfnt)
	var tableSum uint32
	for i, tag := range tags {
		data := tables[tag]
		sum := checksum(data)
		record := sfnt[12+16*i:]
		copy(record, tag)
		binary.BigEndian.PutUint32(record[4:], sum)
		binary.BigEndian.PutUint32(record[8:], uint32(totalSFNT))
		binary.BigEndian.PutUint32(record[12:], uint32(len(data)))
		totalSFNT += pad4(len(data))
		tableSum += sum
	}
	binary.BigEndian.PutUint32(head[8:], 0xB1B0AFBA-checksum(sfnt)-tableSum)

	headerSize := 44 + 20*numTables
	var body bytes.Buffer
	directory := make([]byte, 20*numTables)
	for i, tag := range tags {
		data := tables[tag]
		stored := data
		var compressed bytes.Buffer
		writer, err := zlib.NewWriterLevel(&compressed, zlib.BestCompression)
		if err != nil {
			return nil, err
		}
		if _, err := writer.Write(data); err != nil {
			return nil, err
		}
		if err := writer.Close(); err != nil {
			return nil, err
		}
		if compressed.Len() < len(data) {
			stored = compressed.Bytes()
		}
		entry := directory[20*i:]
		copy(entry, tag)
		binary.BigEndian.PutUint32(entry[4:], uint32(headerSize+body.Len()))
		binary.BigEndian.PutUint32(entry[8:], uint32(len(stored)))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(data)))
		copy(entry[16:20], sfnt[12+16*i+4:])
		body.Write(stored)
		body.Write(make([]byte, pad4(body.Len())-body.Len()))
	}
	header := make([]byte, 44)
	copy(header[0:], "wOFF")
	copy(header[4:], sfnt[0:4])
	binary.BigEndian.PutUint32(header[8:], uint32(headerSize+body.Len()))
	binary.BigEndian.PutUint16(header[12:], uint16(numTables))
	binary.BigEndian.PutUint32(header[16:], uint32(totalSFNT))
	binary.BigEndian.PutUint16(header[20:], 1)

	out := append(header, directory...)
	return append(out, body.Bytes()...), nil
}
