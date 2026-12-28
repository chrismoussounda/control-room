package load

import (
	"reflect"
	"testing"
)

func TestWhatEachSessionUses(t *testing.T) {
	running := []process{
		{pid: 10, parent: 1, name: "claude.exe", started: 100, memory: 900},
		{pid: 11, parent: 10, name: "bash.exe", started: 110, memory: 5},
		{pid: 12, parent: 11, name: "node.exe", started: 120, memory: 700},
		{pid: 20, parent: 11, name: "claude.exe", started: 130, memory: 800, session: "web"},
		{pid: 21, parent: 20, name: "java.exe", started: 140, memory: 1500},
		{pid: 30, parent: 1, name: "claude.exe", started: 200, memory: 300},
		{pid: 31, parent: 30, name: "old.exe", started: 150, memory: 400},
		{pid: 22, parent: 20, name: "helper.exe", started: 141, memory: 7, session: "web", sessionPID: 10},
		{pid: 50, parent: 77, name: "gradle.exe", started: 300, memory: 60, session: "web"},
		{pid: 51, parent: 50, name: "worker.exe", started: 310, memory: 40},
		{pid: 52, parent: 77, name: "left.exe", started: 300, memory: 60, session: "closed"},
		{pid: 53, parent: 77, name: "server.exe", started: 300, memory: 3, session: "before-clear", sessionPID: 20},
		{pid: 54, parent: 77, name: "older.exe", started: 120, memory: 2, sessionPID: 20},
		{pid: 60, parent: 1, name: "claude.exe", started: 400, memory: 900, session: "web"},
		{pid: 61, parent: 60, name: "tsc.exe", started: 410, memory: 200},
		{pid: 70, parent: 11, name: "agent.exe", started: 420, memory: 30, session: "web", sessionPID: 10},
		{pid: 71, parent: 70, name: "build.exe", started: 430, memory: 3000, session: "web", sessionPID: 10},
		{pid: 72, parent: 70, name: "claude.exe", started: 430, memory: 700},
		{pid: 73, parent: 72, name: "lint.exe", started: 440, memory: 11},
		{pid: 40, parent: 40, name: "loop.exe", started: 1, memory: 9},
	}
	got := bySession(running, map[int]string{10: "web", 60: "web", 20: "phone", 30: "quiet", 72: "hosted", 99: "gone"}, 70)
	want := []Session{
		{ID: "phone", Memory: 1510, Program: "java.exe"},
		{ID: "web", Memory: 1005, Program: "node.exe"},
		{ID: "hosted", Memory: 11, Program: "lint.exe"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
}
