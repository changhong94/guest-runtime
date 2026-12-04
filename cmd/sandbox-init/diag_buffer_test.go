package main

import (
	"encoding/binary"
	"golang.org/x/sys/unix"
	"testing"
)

func TestDiagRecordsOwnBytesAcrossScratchReuse(t *testing.T) {
	scratch := make([]byte, 65536)
	binary.NativeEndian.PutUint32(scratch, 88)
	binary.NativeEndian.PutUint16(scratch[4:], diagGet)
	binary.NativeEndian.PutUint32(scratch[8:], 1)
	scratch[16] = unix.AF_INET
	scratch[20] = 42
	records, _, err := parseDiagReply(scratch[:88], 1)
	if err != nil || len(records) != 1 {
		t.Fatalf("records=%v err=%v", records, err)
	}
	clear(scratch)
	if records[0].id[0] != 42 {
		t.Fatal("parsed identity aliases reusable socket buffer")
	}
}
