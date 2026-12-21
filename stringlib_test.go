package lua

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestStringPatternContextCancel(t *testing.T) {
	cases := []struct {
		name   string
		script string
	}{
		{
			name:   "find backtracking",
			script: `string.find(string.rep("a", 60), string.rep("a-", 30) .. "b")`,
		},
		{
			name:   "find balanced brace",
			script: `string.find(string.rep("(", 1e7), "%b()")`,
		},
		{
			name:   "find backreference",
			script: `string.find(string.rep("a", 1e5) .. "c", "(.*)%1b")`,
		},
		{
			name:   "match backtracking",
			script: `string.match(string.rep("a", 60), string.rep("a-", 30) .. "b")`,
		},
		{
			name:   "gmatch backtracking",
			script: `string.gmatch(string.rep("a", 60), string.rep("a-", 30) .. "b")`,
		},
		{
			name:   "gsub backtracking",
			script: `string.gsub(string.rep("a", 60), string.rep("a-", 30) .. "b", "")`,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
			defer cancel()

			errCh := make(chan error, 1)
			go func() {
				L := NewState()
				defer L.Close()
				L.SetContext(ctx)
				errCh <- L.DoString(tc.script)
			}()

			select {
			case err := <-errCh:
				if err == nil {
					t.Fatalf("expected context error, got nil")
				}
				if !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
					t.Fatalf("expected %q in error, got %q", context.DeadlineExceeded.Error(), err.Error())
				}
			case <-time.After(2 * time.Second):
				t.Fatalf("pattern matching ignored canceled context")
			}
		})
	}
}

func TestStringGsubContextCancelDuringReplace(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	L := NewState()
	defer L.Close()
	L.SetContext(ctx)

	calls := 0
	L.SetGlobal("repl", L.NewFunction(func(L *LState) int {
		calls++
		if calls == 2 {
			cancel()
		}
		L.Push(LString("b"))
		return 1
	}))

	err := L.DoString(`string.gsub(string.rep("a", 5000), "a", repl)`)
	if err == nil {
		t.Fatalf("expected context canceled error, got nil")
	}
	if !strings.Contains(err.Error(), context.Canceled.Error()) {
		t.Fatalf("expected %q in error, got %q", context.Canceled.Error(), err.Error())
	}
	if calls >= 5000 {
		t.Fatalf("expected replacement loop to stop after cancel, ran %d calls", calls)
	}
}

func TestStringGsubLinear(t *testing.T) {
	L := NewState()
	defer L.Close()

	start := time.Now()
	err := L.DoString(`
		local n = 100000
		local res, count = string.gsub(string.rep("a", n), "a", "b")
		assert(count == n, "unexpected count: " .. tostring(count))
		assert(res == string.rep("b", n), "unexpected result")
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("string.gsub took %v, expected linear time", elapsed)
	}
}

func TestStringGsubEdgeCases(t *testing.T) {
	L := NewState()
	defer L.Close()

	errorIfScriptFail(t, L, `
		local s, n

		s, n = string.gsub("abc", "a*", "X")
		assert(s == "XXbXcX" and n == 4)

		s, n = string.gsub("", "", "X")
		assert(s == "X" and n == 1)

		s, n = string.gsub("abc", ".*", "X")
		assert(s == "XX" and n == 2)

		s, n = string.gsub("abc", "^", "X")
		assert(s == "Xabc" and n == 1)

		s, n = string.gsub("abc", "$", "X")
		assert(s == "abcX" and n == 1)

		s, n = string.gsub("aaaa", "aa", "b")
		assert(s == "bb" and n == 2)

		s, n = string.gsub("abac", "a", "xyz")
		assert(s == "xyzbxyzc" and n == 2)

		s, n = string.gsub("a1b2c3", "%d", {["1"] = "one", ["3"] = "three"})
		assert(s == "aoneb2cthree" and n == 3)

		s, n = string.gsub("a1b2c3", "%d", {})
		assert(s == "a1b2c3" and n == 3)

		s, n = string.gsub("a1b2c3", "%d", function(d)
			if d == "2" then return false end
			return "[" .. d .. "]"
		end)
		assert(s == "a[1]b2c[3]" and n == 3)

		s, n = string.gsub("abc", "(%a)", "%1%1", 2)
		assert(s == "aabbc" and n == 2)
	`)
}
