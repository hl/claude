package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func testRepos() []repoData {
	return []repoData{{name: "alpha", path: "/tmp/alpha", beads: []bead{
		{ID: "alpha-1", Title: "fix the widget", Status: "open", repoName: "alpha"},
		{ID: "alpha-2", Title: "unrelated", Description: "mentions WIDGET inside", Status: "open", repoName: "alpha"},
		{ID: "alpha-3", Title: "nothing", Notes: "note body", Status: "blocked", repoName: "alpha",
			Labels: []string{"needs-human"}},
	}}}
}

func beadIDs(rows []row) []string {
	var out []string
	for _, r := range rows {
		if r.kind == rowBead {
			out = append(out, r.bead.ID)
		}
	}
	return out
}

func TestBuildRowsFilters(t *testing.T) {
	repos := testRepos()
	cases := []struct {
		query string
		want  []string
	}{
		{"", []string{"alpha-3", "alpha-1", "alpha-2", "alpha-3"}}, // docket then repo group
		{"alpha-1", []string{"alpha-1"}},                           // by id
		{"widget", []string{"alpha-1", "alpha-2"}},                 // title + description, case-insensitive
		{"note body", []string{"alpha-3", "alpha-3"}},              // notes, multi-term AND
		{"needs-human", []string{"alpha-3", "alpha-3"}},            // labels
		{"widget nothing", nil},                                    // AND, so no bead has both
		{"zzz", nil},
	}
	for _, c := range cases {
		got := beadIDs(buildRows(repos, c.query))
		if len(got) != len(c.want) {
			t.Errorf("query %q: got %v, want %v", c.query, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("query %q: got %v, want %v", c.query, got, c.want)
				break
			}
		}
	}
}

func key(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func TestSearchKeys(t *testing.T) {
	m := model{cursor: -1, width: 120, height: 30, repos: testRepos()}
	m.rows = buildRows(m.repos, "")
	m.selectNearest("")

	step := func(msg tea.Msg) {
		next, _ := m.Update(msg)
		m = next.(model)
	}

	step(key("/"))
	if !m.searching {
		t.Fatal("/ did not enter search mode")
	}
	for _, r := range []string{"w", "i", "d"} {
		step(key(r))
	}
	if m.query != "wid" || m.beadCount() != 2 {
		t.Fatalf("after typing: query=%q count=%d", m.query, m.beadCount())
	}
	step(tea.KeyMsg{Type: tea.KeyBackspace})
	if m.query != "wi" {
		t.Fatalf("backspace: query=%q", m.query)
	}
	step(tea.KeyMsg{Type: tea.KeyEnter})
	if m.searching || m.query != "wi" {
		t.Fatalf("enter should keep the filter and leave search: searching=%v query=%q", m.searching, m.query)
	}
	// j/k must navigate again, not type
	step(key("j"))
	if m.query != "wi" {
		t.Fatalf("j typed into query after enter: %q", m.query)
	}
	step(tea.KeyMsg{Type: tea.KeyEscape})
	if m.query != "" || m.beadCount() != 4 {
		t.Fatalf("esc should clear the filter: query=%q count=%d", m.query, m.beadCount())
	}
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEscape}); cmd == nil {
		t.Fatal("esc with no filter should quit")
	}
}

func TestChipOrderingAndWidth(t *testing.T) {
	chips := beadChips(&bead{Labels: []string{"needs-verification", "ready-for-agent", "needs-human"}})
	want := []string{"needs-human", "ready-for-agent", "needs-verification"} // urgency order
	for i, c := range chips {
		if c.name != want[i] {
			t.Fatalf("chip order: got %v at %d, want %s", c.name, i, want[i])
		}
	}
	// styled and plain forms must measure the same, or the selected row shifts
	for _, c := range append(chips, labelChip{name: "needs-info", n: 12}) {
		if got := lipgloss.Width(c.render(chipPlain, false)); got != c.width(false) {
			t.Errorf("%q plain width %d, want %d", c.name, got, c.width(false))
		}
	}
}

func TestRenderChipsBudget(t *testing.T) {
	chips := []labelChip{{name: "needs-verification", n: 1}, {name: "ready-for-agent", n: 1}}
	if s, w := renderChips(chips, 80, chipPlain); w != 38 || s != "[needs-verification] [ready-for-agent]" {
		t.Errorf("unbudgeted: %q (w=%d)", s, w)
	}
	// too narrow to spell them out: every chip shortens, none is dropped
	if s, w := renderChips(chips, 25, chipPlain); s != "[verification] [agent]" || w != 22 {
		t.Errorf("shortened: %q (w=%d)", s, w)
	}
	// narrower still: the least urgent chip becomes a +N marker
	if s, w := renderChips(chips, 18, chipPlain); s != "[verification] +1" || w != 17 {
		t.Errorf("budgeted: %q (w=%d)", s, w)
	}
	// nothing fits: the marker alone, and never with a stray leading space
	if s, w := renderChips(chips, 10, chipPlain); s != "+2" || w != 2 {
		t.Errorf("no room at all: %q (w=%d)", s, w)
	}
	if s, w := renderChips(chips, 1, chipPlain); s != "" || w != 0 {
		t.Errorf("no room even for a marker: %q (w=%d)", s, w)
	}
	// needs-human keeps its full name at any width: "human" alone would be
	// indistinguishable from ready-for-human
	if s, _ := renderChips([]labelChip{{name: "needs-human", n: 1}}, 13, chipPlain); s != "[needs-human]" {
		t.Errorf("needs-human shortened: %q", s)
	}
}

func TestBeadLineFitsWidth(t *testing.T) {
	rows := []row{
		{kind: rowBead, bead: &bead{ID: "alpha-1", Title: "fix the widget before it rots", Status: "open", Priority: 2,
			Labels: []string{"needs-human", "needs-verification"}}},
		{kind: rowBead, bead: &bead{ID: "alpha-2", Title: "no labels here", Status: "open", Priority: 1}},
	}
	m := model{}
	for _, width := range []int{40, 60, 80, 120, 200} {
		idW := idColumn(rows)
		plan := planChips(rows, clampInt(width-idW-12-2-1-minChipTitle, 0, width/3))
		var seen []int
		for _, r := range rows {
			for _, sel := range []bool{false, true} {
				if got := lipgloss.Width(m.beadLine(r.bead, width, idW, plan, sel)); got != width {
					t.Errorf("width %d selected=%v: line renders %d columns", width, sel, got)
				}
			}
			// the label column is fixed, so every title starts in one column
			line := m.beadLine(r.bead, width, idW, plan, true)
			seen = append(seen, lipgloss.Width(line[:strings.Index(line, r.bead.Title[:5])]))
		}
		if seen[0] != seen[1] {
			t.Errorf("width %d: titles start at %v, want one column", width, seen)
		}
	}
}

func TestBuildRowsTallyRow(t *testing.T) {
	rows := buildRows(testRepos(), "")
	var tally []labelChip
	for i, r := range rows {
		if r.kind == rowLabels {
			if rows[i-1].kind != rowHeader {
				t.Fatal("tally row must sit directly under its repo header")
			}
			tally = r.chips
		}
	}
	if len(tally) != 1 || tally[0].name != "needs-human" || tally[0].n != 1 {
		t.Fatalf("tally: %+v", tally)
	}
	// the tally counts only what survives the filter
	for _, r := range buildRows(testRepos(), "widget") {
		if r.kind == rowLabels {
			t.Fatalf("filtered-out labels still tallied: %+v", r.chips)
		}
	}
}
