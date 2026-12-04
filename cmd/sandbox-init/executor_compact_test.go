package main

import (
	"encoding/json"
	"github.com/kuasar-sandbox/guest-runtime/pkg/guestabi/proto"
	"golang.org/x/sys/unix"
	"os"
	"strings"
	"testing"
)

func TestCompactExecutorFrameAndOwner(t *testing.T) {
	for _, size := range []int{8, 200000} {
		left, right := executorPairForTest(t)
		f, err := os.CreateTemp(t.TempDir(), "owner")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if _, err = f.WriteString("preserved"); err != nil {
			t.Fatal(err)
		}
		body, _ := json.Marshal(map[string]string{"value": strings.Repeat("x", size)})
		done := make(chan error, 1)
		go func() {
			err := left.send(executorMessage{Op: "resume_attach", Restore: &executorRestore{Type: proto.TypeRestoreAck, Epoch: 9, Init: body, Quiet: true}}, int(f.Fd()))
			if err == nil {
				err = left.send(executorMessage{Op: "next", ID: 42}, -1)
			}
			done <- err
		}()
		msg, fd, err := right.receive()
		if err != nil {
			t.Fatal(err)
		}
		if fd < 0 {
			t.Fatal("missing descriptor")
		}
		b := make([]byte, 9)
		n, err := unix.Pread(fd, b, 0)
		unix.Close(fd)
		if err != nil || string(b[:n]) != "preserved" {
			t.Fatal("descriptor changed")
		}
		if msg.Request != nil || msg.Restore == nil || msg.Restore.Epoch != 9 || !msg.Restore.Quiet || string(msg.Restore.Init) != string(body) {
			t.Fatal("restore payload changed")
		}
		next, fd, err := right.receive()
		if err != nil || fd != -1 || next.ID != 42 {
			t.Fatal("frame boundary changed")
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
}
func TestCompactExecutorRejectsAmbiguousEnvelope(t *testing.T) {
	e := &innerExecutor{}
	fd := -1
	for _, msg := range []executorMessage{{Op: "resume_attach", Restore: &executorRestore{}, Request: &proto.Message{}}, {Op: "session", Restore: &executorRestore{}}} {
		if _, err := e.handle(msg, &fd); err == nil {
			t.Fatal("invalid envelope accepted")
		}
	}
}
