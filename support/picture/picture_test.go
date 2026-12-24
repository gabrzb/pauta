package picture_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/png"
	"testing"

	"app/support/picture"
)

func TestDecodeRefusesAPictureTooBigToOpen(t *testing.T) {
	var small bytes.Buffer
	if err := png.Encode(&small, image.NewGray(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	if _, err := picture.Decode(bytes.NewReader(small.Bytes())); err != nil {
		t.Fatalf("a small picture failed: %v", err)
	}

	huge := bytes.Clone(small.Bytes())
	binary.BigEndian.PutUint32(huge[16:], 60_000)
	binary.BigEndian.PutUint32(huge[20:], 60_000)
	binary.BigEndian.PutUint32(huge[29:], crc32.ChecksumIEEE(huge[12:29]))
	if _, err := picture.Decode(bytes.NewReader(huge)); !errors.Is(err, picture.ErrTooBig) {
		t.Fatalf("err = %v, want ErrTooBig", err)
	}
}
