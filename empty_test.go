// Copyright (C) 2017-2026 R. S. Doiel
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

/** TestFromFountainSkipsEmptyLines checks that the blank lines Fountain
 * needs between elements do not become paragraphs. Final Draft has no
 * "Empty" paragraph type (it spaces elements from ElementSettings), so
 * each blank line was written as an unknown <Paragraph Type="Empty">.
 */
func TestFromFountainSkipsEmptyLines(t *testing.T) {
	src := "INT. KITCHEN - DAY\n\nAnna waits.\n\nANNA\n(quietly)\nHello.\n\nEXT. ROAD - NIGHT\n\nRain.\n"
	screenplay, err := fountain.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	doc := NewFinalDraft()
	doc.FromFountain(screenplay)
	want := []string{"Scene Heading", "Action", "Character", "Parenthetical", "Dialogue", "Scene Heading", "Action"}
	got := []string{}
	for _, p := range doc.Content.Paragraph {
		got = append(got, p.Type)
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("paragraph types\n got %q\nwant %q", got, want)
	}
	src2, err := doc.ToXML()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(src2), `Type="Empty"`) {
		t.Errorf("XML still has an Empty paragraph")
	}
	// The text still reads back as the same Fountain elements.
	back, err := fountain.Parse([]byte(doc.String()))
	if err != nil {
		t.Fatal(err)
	}
	types := []string{}
	for _, e := range back.Elements {
		if e.Type != fountain.EmptyType {
			types = append(types, e.TypeName())
		}
	}
	if strings.Join(types, "|") != strings.Join(want, "|") {
		t.Errorf("Fountain read back from String()\n got %q\nwant %q\n%s", types, want, doc.String())
	}
}
