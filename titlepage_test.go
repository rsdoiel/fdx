// Copyright (C) 2026 R. S. Doiel
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.
package fdx

import (
	"strings"
	"testing"

	"github.com/rsdoiel/fountain"
)

// The title page has to be written with Fountain keys, or a reader takes it
// for the start of the script. FDX does not say what each paragraph is, so
// the first is the Title and the rest are Notes.
func TestTitlePageReadsBackAsTitlePage(t *testing.T) {
	sample, err := ParseFile("testdata/sample-05.fdx")
	if err != nil {
		t.Fatal(err)
	}
	screenplay, err := fountain.Parse([]byte(sample.String()))
	if err != nil {
		t.Fatal(err)
	}
	if len(screenplay.TitlePage) != 2 {
		t.Fatalf("title page fields: %d\n%s", len(screenplay.TitlePage), sample.String())
	}
	title, notes := screenplay.TitlePage[0], screenplay.TitlePage[1]
	if title.Name != "Title" || title.Content != "_Troubled Sleep_" /* underlined in the sample */ {
		t.Errorf("title %q = %q", title.Name, title.Content)
	}
	for _, want := range []string{"Written by", "Jane Doe", "1234 5th Avenue"} {
		if notes.Name != "Notes" || !strings.Contains(notes.Content, want) {
			t.Errorf("notes %q = %q, missing %q", notes.Name, notes.Content, want)
		}
	}
	for _, e := range screenplay.Elements {
		if strings.Contains(e.Content, "Jane Doe") || strings.Contains(e.Content, "Written by") {
			t.Errorf("title page text read as %s: %q", e.TypeName(), e.Content)
		}
	}
}

// Converting that Fountain back to FDX keeps the title page text.
func TestTitlePageSurvivesRoundTrip(t *testing.T) {
	sample, err := ParseFile("testdata/sample-05.fdx")
	if err != nil {
		t.Fatal(err)
	}
	screenplay, err := fountain.Parse([]byte(sample.String()))
	if err != nil {
		t.Fatal(err)
	}
	back := NewFinalDraft()
	back.FromFountain(screenplay)
	got := back.TitlePage.String()
	for _, want := range []string{"Troubled Sleep", "Written by", "Jane Doe", "1234 5th Avenue"} {
		if !strings.Contains(got, want) {
			t.Errorf("lost %q:\n%s", want, got)
		}
	}
}
