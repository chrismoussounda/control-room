package busy

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCommandsReservedForTheUser(t *testing.T) {
	tests := []struct {
		powershell     bool
		reserved, free []string
	}{
		{
			reserved: []string{
				"git push", "git push -u origin main", "cd x && git commit -m \"a\" && git push; echo $?",
				`git -C "/a b" push`, "git -c a.b=c push", "GIT_TRACE=1 git push", "(cd x; git push)", "ls\ngit push",
				"if go test ./...; then git push; fi", "for b in a b; do git branch -D $b; done", "! git push",
				"sudo rm x", "timeout 60 git push", "ls | xargs -n 1 rm", "bash -c 'git push'", `"git" push`,
				"git -C ${dir} push", "echo $(git push)", "make 2>&1 && git push", "/usr/bin/git.exe push",
				"# don't wait\ngit push\necho 'x'", "gh pr \\\ncreate", "cat <<EOF\ntext\nEOF\ngit push",
				"gh pr create --body-file b", "gh pr merge 9", "gh -R o/r pr merge 9", "gh release create v1", "gh workflow run x",
				"git branch -D old", "git branch --delete old", "git tag -d v1", "git stash drop", "git worktree remove x",
				"git reset --hard HEAD~1", "git reset HEAD~1 --hard", "git reset -q --hard", "git checkout -- .", "git restore x",
				"git clean -fd", "git clean -d -f", "rm -rf build",
				"npx vercel --prod", "npx -y vercel --prod", "pnpm dlx vercel deploy", "wrangler deploy",
				"npm publish", "pnpm -r publish", "npm --prefix web publish",
				"docker compose -f docker-compose.prod.yml up -d", `docker compose -f "docker-compose.prod.yml" up -d`,
				"docker compose -f docker-compose.prod.yml \\\n  up -d", "docker-compose -f docker-compose.production.yml down",
				`URL="$(gh pr create --fill)"`, `echo "$(git push 2>&1)"`, "echo \"`git push`\"",
				"git commit -m \"$(cat <<'EOF'\nfix the 5\" screen\nEOF\n)\" && git push",
				`cmd //c "rmdir /s /q build"`, "bash -ec 'git push'", "bash <<'EOF'\ncd web\ngit push\nEOF", "cat <<EOF | sh\ngit push\nEOF",
				"npx vercel --yes", "vercel", "vercel ./dist", "vercel rm my-app --yes", "vercel promote x", "pnpm vercel --prod",
				"bun x wrangler deploy", "npm exec -- vercel deploy", "pnpx vercel", "yarn npm publish",
				"gh api -X PUT repos/o/r/pulls/9/merge", "gh api --method=DELETE x", "gh api repos/o/r/issues -f title=x",
				"gh api graphql -f query='mutation { x }'", "gh pr close 9 --delete-branch", "gh release upload v1 x",
				"find . -name '*.log' -delete", "find build -type f -exec rm {} +", `find . -exec grep x {} \; -exec rm {} \;`, "ls | xargs -I{} rm {}",
				"LIMIT=$((1<<20))\ngit push", "((x = 1 << 2))\ngit push", `git commit -m $'don\'t retry' && git push`,
				"git push>push.log 2>&1", "2>/dev/null git push", "git push &> log", "eval \"git push\"", "winpty gh pr create", "nice -n 5 git push",
				"git checkout -f main", "git switch --discard-changes main", "git rm -rf src/old", "{ git push; }",
			},
			free: []string{
				"git ls-files | xargs grep -n rm", "command -v rm", "vercel --version", "vercel logs x", "pnpm rm lodash", "npx prettier --check .",
				"gh api repos/o/r/pulls/9", "gh api -X GET search/issues -f q=x", "gh api graphql -f query='{ viewer { login } }'",
				"find . -name push", "find . -exec grep rm {} +", "git rm --cached x", "echo push > rm", "echo \"$(git status) push\"",
				"cat <<EOF > notes.md\ngit push\nEOF", "echo $((1<<2))", "echo ${x:-git push}", "wc -l < rm", "cat <<< 'git push'",
				"", "git", "git status", "git stash push", "git log --grep push", "gh pr view 9", "gh pr list", "gh pr",
				"echo 'git push -u origin main' >> notes.md", `git commit -m "docs: explain git push"`,
				"cat >> HANDOFF.md <<'EOF'\n- waits for a yes: `git push -u origin main`\ngit push\nEOF\ngit status",
				"cat <<-EOF\n\tgit push\n\tEOF\nls", "# git push", "git branch -v", "git reset file.go", "git restore --staged x",
				"git clean -n -f", "git checkout main", "git checkout -b x", "npm run format", "npm run publish", "npm test",
				"grep -rm1 push .", "docker compose up -d", "docker compose -f docker-compose.prod.yml config", "vercel env ls",
				"echo 'open", "ls \\", "cat <<", "cat <<EOF\nno end",
			},
		},
		{
			powershell: true,
			reserved: []string{
				"remove-item build -Recurse -Force", "Remove-Item x", "ri x", "rd x", "erase x", "DEL x",
				"Set-Location \"C:\\proj\\\"; git push origin \"main\"", "gh pr `\ncreate", "if ($?) { git push }",
				"& 'C:\\Program Files\\Git\\bin\\git.exe' push", "Get-ChildItem | ForEach-Object {git push}",
				"$out = git push 2>&1; $out", "$url=gh pr create --fill", "[string]$out = git push", "npm.cmd publish", "npx.cmd vercel --prod",
				"iex 'git push'", "Start-Process git -ArgumentList push -Wait", "Start-Process -FilePath git.exe -ArgumentList 'push','origin'",
				"Write-Output \"$(git push)\"",
			},
			free: []string{
				"$x = 1", "$x = git status", "$env:A = 'git push'", "Get-Content x", "git commit -m @'\nfeat: x\n\ngit push\n'@", "Write-Output \"say `\"git push`\"\"", "git commit -m @'\nno end",
			},
		},
	}
	for _, tt := range tests {
		for _, command := range tt.reserved {
			if !reservedForUser(command, tt.powershell) {
				t.Errorf("%q went through", command)
			}
		}
		for _, command := range tt.free {
			if reservedForUser(command, tt.powershell) {
				t.Errorf("%q was held back", command)
			}
		}
	}
}

func TestAnswerToEachEvent(t *testing.T) {
	const stop = `{"hook_event_name":"Stop","session_id":"s","last_assistant_message":`
	const again = `{"hook_event_name":"Stop","session_id":"s","stop_hook_active":true,"last_assistant_message":`
	const block = `"decision":"block"`
	tests := []struct {
		name        string
		before      []Kind
		event, want string
		kept        Kind
		detail      string
	}{
		{"a question", nil, `{"hook_event_name":"PreToolUse","tool_name":"AskUserQuestion","tool_input":{"questions":[{"question":"Which?","options":[{"label":"A"},{"label":"B"}]}]}}`, `"permissionDecision":"deny"`, KindQuestion, "Which?\n- A\n- B"},
		{"a push", nil, `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"git push"}}`, `"permissionDecision":"deny"`, KindHeld, "git push"},
		{"a deletion in PowerShell", nil, `{"hook_event_name":"PreToolUse","tool_name":"PowerShell","tool_input":{"command":"ri x"}}`, `"permissionDecision":"deny"`, KindHeld, "ri x"},
		{"another command", nil, `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"go test ./..."}}`, `null`, "", ""},
		{"a stop on a question", nil, stop + `"Shall I push?"}`, block, KindRelaunch, "Shall I push?"},
		{"a stop on a question and a recommendation", nil, stop + `"Which name?\n\nI recommend the first."}`, block, KindRelaunch, "Which name?\n\nI recommend the first."},
		{"a stop on a question that ends with a link", nil, stop + `"Can I merge https://x.example/pull/9?"}`, block, KindRelaunch, "Can I merge https://x.example/pull/9?"},
		{"a stop on a question in bold that ends with a link", nil, stop + `"**Can I merge https://x.example/pull/9?**"}`, block, KindRelaunch, "**Can I merge https://x.example/pull/9?**"},
		{"a stop with no question", nil, stop + `"Done: ~a ? b : c~, see https://x.example/?q=1\n\n~~~\nls ?.txt\n~~~"}`, `null`, "", ""},
		{"a stop after a relaunch", []Kind{KindRelaunch, KindHeld}, again + `"Shall I push?"}`, `null`, KindOutcome, "Shall I push?"},
		{"a stop after another hook's relaunch", nil, again + `"Which name?"}`, block, KindRelaunch, "Which name?"},
		{"a new turn after a relaunch that was cut", []Kind{KindRelaunch}, stop + `"Which name?"}`, block, KindRelaunch, "Which name?"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keeper := Beside(filepath.Join(t.TempDir(), "agent.json"))
			for _, kind := range tt.before {
				if err := keeper.Record(Entry{Kind: kind, Session: "s"}); err != nil {
					t.Fatal(err)
				}
			}
			event, err := ReadEvent(strings.NewReader(strings.ReplaceAll(tt.event, "~", "`")))
			if err != nil {
				t.Fatal(err)
			}
			reply, err := keeper.Handle(event, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			answer, err := json.Marshal(reply)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(answer), tt.want) {
				t.Errorf("answer %s, want %s", answer, tt.want)
			}
			entries, err := keeper.Entries()
			if err != nil {
				t.Fatal(err)
			}
			var kept Entry
			if len(entries) > len(tt.before) {
				kept = entries[0]
			}
			if kept.Kind != tt.kept || kept.Detail != tt.detail {
				t.Errorf("kept %+v, want %s %q", kept, tt.kept, tt.detail)
			}
		})
	}
}

func TestSessionIsNotSentOnWithoutATrace(t *testing.T) {
	keeper := Beside(filepath.Join(t.TempDir(), "missing", "agent.json"))
	answer, err := keeper.Handle(Event{Name: "Stop", Relaunched: true, LastMessage: "Which?"}, time.Now())
	if answer != nil || err == nil {
		t.Fatalf("answer %v, error %v: the session would be sent on for ever", answer, err)
	}
}

func TestAQuestionComesBackAfterALongAbsence(t *testing.T) {
	keeper := Beside(filepath.Join(t.TempDir(), "agent.json"))
	entries := []Entry{{Kind: KindQuestion, Session: "s1", Detail: "Which colour?"}}
	for range journalShown + 20 {
		entries = append(entries, Entry{Kind: KindHeld, Session: "s2", Detail: "git push"})
	}
	for _, e := range entries {
		if err := keeper.Record(e); err != nil {
			t.Fatal(err)
		}
	}
	answer, err := keeper.Back(Event{Name: "UserPromptSubmit", Session: "s1"}, time.Now())
	if text, _ := json.Marshal(answer); err != nil || !strings.Contains(string(text), "Which colour?") {
		t.Errorf("got %s, %v", text, err)
	}
}

func TestQuestionsComeBackOnce(t *testing.T) {
	keeper := Beside(filepath.Join(t.TempDir(), "agent.json"))
	now := time.Now()
	for _, e := range []Entry{
		{Kind: KindQuestion, Session: "s1", Detail: "Which colour?\n- Red"},
		{Kind: KindHeld, Session: "s1", Detail: "git push"},
		{Kind: KindRelaunch, Session: "s1", Detail: "Shall I push?"},
		{Kind: KindOutcome, Session: "s1", Detail: "I went on."},
		{Kind: KindQuestion, Session: "s2", Detail: "Not mine?"},
	} {
		if err := keeper.Record(e); err != nil {
			t.Fatal(err)
		}
	}
	back := func(name, session string) string {
		t.Helper()
		answer, err := keeper.Back(Event{Name: name, Session: session}, now)
		if err != nil {
			t.Fatal(err)
		}
		text, _ := json.Marshal(answer)
		return string(text)
	}
	if got := back("Stop", "s1"); got != "null" {
		t.Errorf("another event: %s", got)
	}
	got := back("UserPromptSubmit", "s1")
	first, second := strings.Index(got, "Which colour?"), strings.Index(got, "Shall I push?")
	if first < 0 || second < first || strings.Contains(got, "Not mine") || strings.Contains(got, "went on.\"") || strings.Contains(got, "git push") {
		t.Errorf("got %s", got)
	}
	if got := back("UserPromptSubmit", "s1"); got != "null" {
		t.Errorf("a second time: %s", got)
	}
	if got := back("UserPromptSubmit", "s2"); !strings.Contains(got, "Not mine?") {
		t.Errorf("the other session: %s", got)
	}
}
