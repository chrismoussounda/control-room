package turns

import (
	"os"
	"path/filepath"
	"testing"
)

func project(t *testing.T, list string) string {
	t.Helper()
	root := t.TempDir()
	inside := filepath.Join(root, "web", "src")
	for _, dir := range []string{inside, filepath.Join(root, ".regie")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, heavyFile), []byte(list), 0o600); err != nil {
		t.Fatal(err)
	}
	return inside
}

func TestWhatACommandNeeds(t *testing.T) {
	folder := project(t, `{"commands":[{"match":"","memory":9},{"match":"vitest run$","memory":700},{"match":"vitest|gradlew","memory":200}]}`)
	for command, megabytes := range map[string]uint64{
		"npx vitest run":                                       700,
		"npx vitest run a.test.ts":                             200,
		"cd app && ./gradlew lint":                             200,
		"git status":                                           0,
		"agent run -memory 5 -- npx vitest":                    0,
		`"C:/Regie/agent.exe" run -- vitest`:                   0,
		"agent run -- pnpm lint && npx vitest":                 200,
		"agent run -memory 5 \\\n -- npx vitest":               0,
		"agent run -memory 5 `\r\n -- npx vitest":              0,
		`agent turn take -needs phone -what "vitest on it"`:    0,
		"agent turn status; npx vitest run":                    700,
		"agent run -- bash -c 'cd app && npx vitest'":          0,
		"echo the agent runs && npx vitest x":                  200,
		"pnpm --filter agent run vitest":                       200,
		`"C:\Program Files\agent.exe" run -- vitest`:           0,
		"CI=1 ./agent run -- npx vitest":                       0,
		`git commit -m "move to vitest"`:                       0,
		`bash -c "cd app && npx vitest run"`:                   700,
		"# don't wait\nagent run -- pnpm lint\nnpx vitest run": 700,
		`echo \"; npx vitest run`:                              700,
	} {
		if got, _, err := heavyNeeds(folder, command, '\\'); err != nil || got != megabytes*megabyte {
			t.Errorf("%s: %d MB, %v, want %d", command, got>>20, err, megabytes)
		}
	}
	root := filepath.Dir(filepath.Dir(folder))
	for _, command := range []string{"cd " + filepath.Base(root) + " && npx vitest run", `cd "` + folder + `"; npx vitest run`} {
		if got, _, err := heavyNeeds(filepath.Dir(root), command, '\\'); err != nil || got != 700*megabyte {
			t.Errorf("%s: %d MB, %v", command, got>>20, err)
		}
	}
	if got, _, err := heavyNeeds(t.TempDir(), "npx vitest run", '\\'); err != nil || got != 0 {
		t.Errorf("without a list: %d, %v", got, err)
	}
	for _, broken := range []string{"{", `{"commands":[{"match":"(","memory":1}]}`} {
		if _, _, err := heavyNeeds(project(t, broken), "x", '\\'); err == nil {
			t.Errorf("%s was read without a word", broken)
		}
	}
}

func TestACommandCanNeedDiskOnly(t *testing.T) {
	memory, disk, err := heavyNeeds(project(t, `{"commands":[{"match":"^docker build","disk":3000}]}`), "docker build .", '\\')
	if err != nil || memory != 0 || disk != 3000*megabyte {
		t.Errorf("%d MB, %d MB of disk, %v", memory>>20, disk>>20, err)
	}
}

func TestAPatternCanBeTiedToTheProgram(t *testing.T) {
	folder := project(t, `{"commands":[{"match":"^(npx )?vitest","memory":200}]}`)
	for command, megabytes := range map[string]uint64{
		"cd app; CI=1 npx vitest": 200, "grep -rn vitest .": 0, "agent run -- npx vitest > vitest.log; tail vitest.log": 0,
	} {
		if got, _, err := heavyNeeds(folder, command, '`'); err != nil || got != megabytes*megabyte {
			t.Errorf("%s: %d MB, %v", command, got>>20, err)
		}
	}
}
