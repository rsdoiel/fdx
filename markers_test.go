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

// TestFromFountainStripsMarkers: Fountain's forcing markers are not part of
// the text Final Draft should carry, and the text must still read back from
// String() as the same elements.
func TestFromFountainStripsMarkers(t *testing.T) {
	src := "INT. A - DAY\n\n!SCANNING...\n\n.ROAD\n\n@McCLANE\nYippee.\n\n~La la\n\nShe waits.\n\n> FADE TO BLACK.\n\n> THE END <\n"
	screenplay, err := fountain.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	doc := NewFinalDraft()
	doc.FromFountain(screenplay)
	var got []string
	for _, p := range doc.Content.Paragraph {
		s := p.Type + "|" + p.Text[0].InnerText
		if p.Alignment != "" {
			s += "|" + p.Alignment
		}
		got = append(got, s)
	}
	want := []string{
		"Scene Heading|INT. A - DAY",
		"Action|SCANNING...",
		"Scene Heading|ROAD",
		"Character|McCLANE",
		"Dialogue|Yippee.",
		"Singing|La la",
		"Action|She waits.",
		"Transition|FADE TO BLACK.",
		"Action|THE END|Center",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("paragraphs\n got %q\nwant %q", got, want)
	}

	back, err := fountain.Parse([]byte(doc.String()))
	if err != nil {
		t.Fatal(err)
	}
	var before, after []string
	for _, e := range screenplay.Elements {
		if e.Type != fountain.EmptyType {
			before = append(before, e.TypeName()+"|"+strings.ToUpper(e.PlainContent()))
		}
	}
	for _, e := range back.Elements {
		if e.Type != fountain.EmptyType {
			after = append(after, e.TypeName()+"|"+strings.ToUpper(e.PlainContent()))
		}
	}
	if strings.Join(before, "\n") != strings.Join(after, "\n") {
		t.Errorf("round trip\n got %q\nwant %q\n%s", after, before, doc.String())
	}
}
