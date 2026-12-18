package procutil

import (
	"os"
	"testing"
)

func TestAlive(t *testing.T) {
	if !Alive(os.Getpid()) {
		t.Fatal("PID sendiri harus hidup")
	}
	if Alive(0) || Alive(-1) {
		t.Fatal("PID tidak valid harus mati")
	}
	if Alive(100000000) {
		t.Fatal("PID sangat besar harus mati")
	}
}
