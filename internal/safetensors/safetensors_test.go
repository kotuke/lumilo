package safetensors

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestFileBytes(t *testing.T) {
	header := []byte(`{"__metadata__":{"format":"mlx"},"a.ngram_embedding.0.weight":{"dtype":"U32","shape":[4],"data_offsets":[0,16]},` +
		`"a.ngram_embedding.0.scales":{"dtype":"BF16","shape":[2],"data_offsets":[16,20]},"b.weight":{"dtype":"U32","shape":[1],"data_offsets":[20,24]}}`)
	data := binary.LittleEndian.AppendUint64(nil, uint64(len(header)))
	data = append(append(data, header...), make([]byte, 24)...)
	path := filepath.Join(t.TempDir(), "m.safetensors")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	for part, want := range map[string]int64{".ngram_embedding.": 20, "b.weight": 4, "none": 0} {
		if n, err := FileBytes(path, part); err != nil || n != want {
			t.Errorf("%s: %d, %v", part, n, err)
		}
	}
	if _, err := HeaderLen(make([]byte, 8)); err == nil {
		t.Error("an empty header is no header")
	}
}
