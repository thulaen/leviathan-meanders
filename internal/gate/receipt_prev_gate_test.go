// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// The previous gate needs the frozen 42 skills whatever changes, and
// the MISRA review for its triggers, including a submodule alone.
func TestVerifyRefPreviousNeed(t *testing.T) {
	for _, c := range []struct {
		name  string
		idx   *Index
		want  bool
		wantN int
	}{
		{"docs change", &Index{Changed: []string{"docs/a.md"}},
			false, 42},
		{"new submodule", &Index{Changed: []string{"sub"},
			Modes: map[string]string{"sub": "160000"}}, true, 43},
		{"old submodule", &Index{Changed: []string{"sub"},
			Entries: []Entry{{Path: "sub",
				OldMode: "160000"}},
			oldLinks: map[string]bool{"sub": true}}, true, 43},
	} {
		need := previousNeed(c.idx)
		if len(need) != c.wantN {
			t.Fatalf("%s: %d skills, want %d", c.name, len(need),
				c.wantN)
		}
		if scalability := need["scalability-review"]; scalability != "" {
			t.Fatalf("%s: the previous gate needs no %s",
				c.name, "scalability-review")
		}
		got := need[misraReview] != ""
		if got != c.want {
			t.Errorf("%s: MISRA need is %v, want %v (%q)",
				c.name, got, c.want, need[misraReview])
		}
	}
}

// prevSkills stays frozen at the 42 skills the A1A4 gate needed: every
// current skill but scalability-review.
func TestPrevSkillsFrozen(t *testing.T) {
	have := prevSkills()
	if len(have) != 42 {
		t.Fatalf("the previous gate needs 42 skills, got %d", len(have))
	}
	seen := map[string]bool{}
	for _, s := range have {
		if s == "scalability-review" || seen[s] {
			t.Fatalf("bad previous skill list: %q", s)
		}
		seen[s] = true
		if !knownSkill(s) {
			t.Fatalf("unknown previous skill: %q", s)
		}
	}
	var missing []string
	for _, s := range allSkills() {
		if !seen[s] {
			missing = append(missing, s)
		}
	}
	if !slices.Equal(missing, []string{"scalability-review"}) {
		t.Fatalf("the frozen list must be all skills but one: %v",
			missing)
	}
}

// TC-171, E-102: an A1A4 receipt holds the 42 skills with tree and
// wave. It passes at the baseline and is stale after it.
func TestVerifyRefPrevGateReceipt(t *testing.T) {
	dir := buildFixture(t)
	commitAll(t, dir, "old")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	writePreviousReceipt(t, dir, idx, skillRecords(t, dir, idx))
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultOverride, "policy/receipt-format-baseline.txt",
		head+"\n")
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatalf("an A1A4 receipt at the baseline must pass: %v", err)
	}
	writeAt(t, dir, "docs/c.md", "c\n")
	commitAll(t, dir, "new")
	next, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	writePreviousReceipt(t, dir, next, skillRecords(t, dir, next))
	if err := VerifyRef(dir, "HEAD"); !errors.Is(err, errStale) {
		t.Fatalf("an A1A4 receipt after the baseline is stale: %v", err)
	}
}

// E-102: an A1A4 receipt that lacks one of the 42 skills names that
// skill, not "stale".
func TestVerifyRefPrevGateNamesSkill(t *testing.T) {
	dir := buildFixture(t)
	commitAll(t, dir, "root")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	recs := drop(skillRecords(t, dir, idx), "tdd-review")
	writePreviousReceipt(t, dir, idx, recs)
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultOverride, "policy/receipt-format-baseline.txt",
		head+"\n")
	err = VerifyRef(dir, "HEAD")
	if err == nil || errors.Is(err, errStale) ||
		!strings.Contains(err.Error(), "tdd-review") {
		t.Fatalf("want the missing skill named, not stale: %v", err)
	}
}

// E-102: the A1A4 gate needed the MISRA review for a new submodule,
// so an old receipt without that record is refused and names it; with
// the record it passes.
func TestVerifyRefPrevGateSubmodule(t *testing.T) {
	dir := buildFixture(t)
	commitAll(t, dir, "root")
	sha := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	runGit(t, dir, "update-index", "--add", "--cacheinfo",
		"160000,"+sha+",sub")
	commitTree(t, dir, "sub")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if requiredFor(idx)[misraReview] == "" {
		t.Fatal("this commit must need the MISRA review today")
	}
	writePreviousReceipt(t, dir, idx, skillRecords(t, dir, idx))
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultOverride, "policy/receipt-format-baseline.txt",
		head+"\n")
	err = VerifyRef(dir, "HEAD")
	if err == nil || !strings.Contains(err.Error(), misraReview) {
		t.Fatalf("an A1A4 receipt without %s must be refused: %v",
			misraReview, err)
	}
	writePreviousReceipt(t, dir, idx,
		append(skillRecords(t, dir, idx),
			misraRecord(t, dir, idx)))
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatalf("the MISRA record must make it pass: %v", err)
	}
}
