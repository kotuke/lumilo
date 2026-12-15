// Package safetensors reads the header of a safetensors file: a
// little-endian uint64 length, then that many bytes of JSON mapping each
// tensor's name to its dtype, shape and data_offsets (begin and end in the
// data that follows). Syntha reads it to size tensors without their data.
package safetensors

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
)

// MaxHeader bounds a header: Qwen4-35B-A3B's MLX shards hold about 40 KB.
const MaxHeader = 64 << 20

// HeaderLen is the length of the JSON header that the first 8 bytes of a
// file announce.
func HeaderLen(first8 []byte) (int64, error) {
	if len(first8) < 8 {
		return 0, io.ErrUnexpectedEOF
	}
	n := binary.LittleEndian.Uint64(first8)
	if n == 0 || n > MaxHeader {
		return 0, errors.New("safetensors: bad header length")
	}
	return int64(n), nil
}

// Bytes is what the tensors whose names hold part take, by the header's
// data_offsets.
func Bytes(header []byte, part string) (int64, error) {
	var h map[string]json.RawMessage
	if err := json.Unmarshal(header, &h); err != nil {
		return 0, err
	}
	var n int64
	for name, raw := range h {
		if name == "__metadata__" || !strings.Contains(name, part) {
			continue
		}
		var t struct {
			Offsets [2]int64 `json:"data_offsets"`
		}
		if json.Unmarshal(raw, &t) == nil && t.Offsets[1] > t.Offsets[0] {
			n += t.Offsets[1] - t.Offsets[0]
		}
	}
	return n, nil
}

// FileBytes is Bytes of the file at path.
func FileBytes(path, part string) (int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	var first [8]byte
	if _, err := io.ReadFull(f, first[:]); err != nil {
		return 0, err
	}
	n, err := HeaderLen(first[:])
	if err != nil {
		return 0, err
	}
	header := make([]byte, n)
	if _, err := io.ReadFull(f, header); err != nil {
		return 0, err
	}
	return Bytes(header, part)
}

// PLETable is in the names of the tensors of an MLX checkpoint's PLE
// n-gram table (model.layers.1.ple.ple_embedding.ngram_embedding.0.weight
// … .15 of Qwen4-35B-A3B, 11.52 GB in unsloth's 4-bit MLX): the table an
// engine such as Splash streams from the SSD.
const PLETable = ".ple_embedding.ngram_embedding."
