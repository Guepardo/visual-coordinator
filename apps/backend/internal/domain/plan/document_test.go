package plan

import (
	"errors"
	"strings"
	"testing"
)

func TestReviewStateValid(t *testing.T) {
	for _, state := range []ReviewState{ReviewPlanning, ReviewInReview, ReviewApproved} {
		if !state.Valid() {
			t.Fatalf("expected %q to be valid", state)
		}
	}
	for _, state := range []ReviewState{"", "draft", "approved_state"} {
		if state.Valid() {
			t.Fatalf("expected %q to be invalid", state)
		}
	}
}

func TestParseMarkdownEmpty(t *testing.T) {
	for _, input := range []string{"", " \n\n\t\n"} {
		sections, err := ParseMarkdown(input)
		if err != nil {
			t.Fatalf("ParseMarkdown(%q): %v", input, err)
		}
		if len(sections) != 0 {
			t.Fatalf("ParseMarkdown(%q): expected no sections, got %#v", input, sections)
		}
		rendered, err := RenderMarkdown(sections)
		if err != nil || rendered != "" {
			t.Fatalf("RenderMarkdown(%q): rendered=%q err=%v", input, rendered, err)
		}
	}
}

func TestParseMarkdownPreambleAndHeadings(t *testing.T) {
	input := "Introdução\nlinha\n\n# Título 1\n\nCorpo 1.\n\n## Título 2\nSem linha em branco."
	sections, err := ParseMarkdown(input)
	if err != nil {
		t.Fatalf("ParseMarkdown: %v", err)
	}
	if len(sections) != 3 {
		t.Fatalf("expected 3 sections, got %#v", sections)
	}
	want := []Section{
		{Position: 0, Level: 0, Heading: "", BodyMarkdown: "Introdução\nlinha"},
		{Position: 1, Level: 1, Heading: "Título 1", BodyMarkdown: "Corpo 1."},
		{Position: 2, Level: 2, Heading: "Título 2", BodyMarkdown: "Sem linha em branco."},
	}
	for index := range want {
		if sections[index] != want[index] {
			t.Fatalf("section %d: got %#v want %#v", index, sections[index], want[index])
		}
		if sections[index].ID != "" {
			t.Fatalf("section %d: expected empty generated ID, got %q", index, sections[index].ID)
		}
	}
}

func TestParseMarkdownIgnoresHeadingsInCodeFences(t *testing.T) {
	input := strings.Join([]string{
		"# Top",
		"",
		"Before",
		"",
		"```markdown",
		"# Not a heading",
		"text",
		"```",
		"",
		"After",
		"",
		"~~~python",
		"## Also not heading",
		"~~~",
		"",
		"End",
	}, "\n")
	sections, err := ParseMarkdown(input)
	if err != nil {
		t.Fatalf("ParseMarkdown: %v", err)
	}
	if len(sections) != 1 {
		t.Fatalf("expected only top section, got %#v", sections)
	}
	if sections[0].Level != 1 || sections[0].Heading != "Top" {
		t.Fatalf("unexpected heading section: %#v", sections[0])
	}
	wantBody := strings.Join([]string{
		"Before",
		"",
		"```markdown",
		"# Not a heading",
		"text",
		"```",
		"",
		"After",
		"",
		"~~~python",
		"## Also not heading",
		"~~~",
		"",
		"End",
	}, "\n")
	if sections[0].BodyMarkdown != wantBody {
		t.Fatalf("unexpected body:\n%q\nwant:\n%q", sections[0].BodyMarkdown, wantBody)
	}
}

func TestParseMarkdownFenceEdgeCases(t *testing.T) {
	input := strings.Join([]string{
		"```",
		"# hidden",
		"~~~",
		"``",
		"    ```",
		"``` trailing",
		"# still hidden",
		"```   ",
		"# Visible",
		"body",
	}, "\n")
	sections, err := ParseMarkdown(input)
	if err != nil {
		t.Fatalf("ParseMarkdown: %v", err)
	}
	if len(sections) != 2 {
		t.Fatalf("expected preamble and visible heading, got %#v", sections)
	}
	wantPreamble := strings.Join([]string{
		"```",
		"# hidden",
		"~~~",
		"``",
		"    ```",
		"``` trailing",
		"# still hidden",
		"```   ",
	}, "\n")
	if sections[0].Level != 0 || sections[0].BodyMarkdown != wantPreamble {
		t.Fatalf("unexpected preamble: %#v", sections[0])
	}
	if sections[1].Level != 1 || sections[1].Heading != "Visible" || sections[1].BodyMarkdown != "body" {
		t.Fatalf("unexpected heading section: %#v", sections[1])
	}
}

func TestParseMarkdownIndentedFenceIsNotFence(t *testing.T) {
	sections, err := ParseMarkdown("    ```\n# Visible\nbody\n")
	if err != nil {
		t.Fatalf("ParseMarkdown: %v", err)
	}
	if len(sections) != 2 {
		t.Fatalf("expected preamble and heading, got %#v", sections)
	}
	if sections[0].Level != 0 || sections[0].BodyMarkdown != "    ```" {
		t.Fatalf("unexpected preamble: %#v", sections[0])
	}
	if sections[1].Heading != "Visible" || sections[1].BodyMarkdown != "body" {
		t.Fatalf("unexpected section: %#v", sections[1])
	}
}

func TestParseMarkdownBacktickInfoWithBacktickIsNotFence(t *testing.T) {
	sections, err := ParseMarkdown("```a`b\n# Visible\n")
	if err != nil {
		t.Fatalf("ParseMarkdown: %v", err)
	}
	if len(sections) != 2 {
		t.Fatalf("expected preamble and heading, got %#v", sections)
	}
	if sections[0].Level != 0 || sections[0].BodyMarkdown != "```a`b" {
		t.Fatalf("unexpected preamble: %#v", sections[0])
	}
	if sections[1].Heading != "Visible" {
		t.Fatalf("unexpected heading: %#v", sections[1])
	}
}

func TestParseMarkdownShortFenceMarkerIsNotFence(t *testing.T) {
	sections, err := ParseMarkdown("``x\n# Visible\n")
	if err != nil {
		t.Fatalf("ParseMarkdown: %v", err)
	}
	if len(sections) != 2 {
		t.Fatalf("expected preamble and heading, got %#v", sections)
	}
	if sections[0].Level != 0 || sections[0].BodyMarkdown != "``x" {
		t.Fatalf("unexpected preamble: %#v", sections[0])
	}
	if sections[1].Heading != "Visible" {
		t.Fatalf("unexpected heading: %#v", sections[1])
	}
}

func TestParseMarkdownCanonicalizationAndRoundTrip(t *testing.T) {
	input := "\r\n\r\n#   Título   \r\n\r\nParágrafo com acento.\r\nlinha dois\r\n\r\n\r\n## Sub ##\r\n\r\nCorpo\r\n\r\n"
	sections, err := ParseMarkdown(input)
	if err != nil {
		t.Fatalf("ParseMarkdown: %v", err)
	}
	wantSections := []Section{
		{Position: 0, Level: 1, Heading: "Título", BodyMarkdown: "Parágrafo com acento.\nlinha dois"},
		{Position: 1, Level: 2, Heading: "Sub", BodyMarkdown: "Corpo"},
	}
	if len(sections) != len(wantSections) {
		t.Fatalf("unexpected sections: %#v", sections)
	}
	for index := range wantSections {
		if sections[index] != wantSections[index] {
			t.Fatalf("section %d: got %#v want %#v", index, sections[index], wantSections[index])
		}
	}
	wantMarkdown := "# Título\n\nParágrafo com acento.\nlinha dois\n\n## Sub\n\nCorpo\n"
	markdown, err := RenderMarkdown(sections)
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}
	if markdown != wantMarkdown {
		t.Fatalf("rendered markdown:\n%q\nwant:\n%q", markdown, wantMarkdown)
	}
	reparsed, err := ParseMarkdown(markdown)
	if err != nil {
		t.Fatalf("reparse: %v", err)
	}
	again, err := RenderMarkdown(reparsed)
	if err != nil {
		t.Fatalf("render reparsed: %v", err)
	}
	if again != markdown {
		t.Fatalf("round trip is not deterministic: %q != %q", again, markdown)
	}
}

func TestParseMarkdownHeadingEdgeCases(t *testing.T) {
	input := "#\n#no-space\n####### seven\n# C#\n## ###\n#\tTabbed\t##\nbody\n"
	sections, err := ParseMarkdown(input)
	if err != nil {
		t.Fatalf("ParseMarkdown: %v", err)
	}
	if len(sections) != 4 {
		t.Fatalf("expected 4 sections, got %#v", sections)
	}
	if sections[0].Level != 1 || sections[0].Heading != "" ||
		sections[0].BodyMarkdown != "#no-space\n####### seven" {
		t.Fatalf("unexpected first section: %#v", sections[0])
	}
	if sections[1].Level != 1 || sections[1].Heading != "C#" || sections[1].BodyMarkdown != "" {
		t.Fatalf("unexpected second section: %#v", sections[1])
	}
	if sections[2].Level != 2 || sections[2].Heading != "" || sections[2].BodyMarkdown != "" {
		t.Fatalf("unexpected third section: %#v", sections[2])
	}
	if sections[3].Level != 1 || sections[3].Heading != "Tabbed" || sections[3].BodyMarkdown != "body" {
		t.Fatalf("unexpected fourth section: %#v", sections[3])
	}
}

func TestParseMarkdownLimits(t *testing.T) {
	if _, err := ParseMarkdown(string([]byte{0xff, 0xfe})); !errors.Is(err, ErrInvalidUTF8) {
		t.Fatalf("expected ErrInvalidUTF8, got %v", err)
	}
	if _, err := ParseMarkdown("abc\x00def"); !errors.Is(err, ErrNullByte) {
		t.Fatalf("expected ErrNullByte, got %v", err)
	}
	if _, err := ParseMarkdown(strings.Repeat("a", MaxDocumentBytes+1)); !errors.Is(err, ErrDocumentTooLarge) {
		t.Fatalf("expected ErrDocumentTooLarge, got %v", err)
	}

	headingAndBreak := "# Title\n\n"
	boundaryBody := strings.Repeat("a", MaxSectionBytes-len(headingAndBreak))
	sections, err := ParseMarkdown(headingAndBreak + boundaryBody)
	if err != nil {
		t.Fatalf("expected boundary section to be valid: %v", err)
	}
	if len(sections) != 1 || sections[0].BodyMarkdown != boundaryBody {
		t.Fatalf("unexpected boundary section: %#v", sections)
	}
	if _, err := ParseMarkdown(headingAndBreak + boundaryBody + "a"); !errors.Is(err, ErrSectionTooLarge) {
		t.Fatalf("expected ErrSectionTooLarge, got %v", err)
	}

	boundarySections := strings.Repeat("# H\n", MaxSections)
	if _, err := ParseMarkdown(boundarySections); err != nil {
		t.Fatalf("expected %d sections to be valid: %v", MaxSections, err)
	}
	if _, err := ParseMarkdown(strings.Repeat("# H\n", MaxSections+1)); !errors.Is(err, ErrTooManySections) {
		t.Fatalf("expected ErrTooManySections, got %v", err)
	}
}

func TestValidateSection(t *testing.T) {
	validCases := []Section{
		{Level: 0, Heading: "", BodyMarkdown: "preamble"},
		{Level: 6, Heading: "Heading", BodyMarkdown: "body"},
		{Level: 1, Heading: "H", BodyMarkdown: strings.Repeat("a", MaxSectionBytes-len("# H\n\n"))},
	}
	for _, section := range validCases {
		if err := ValidateSection(section); err != nil {
			t.Fatalf("expected valid section %#v, got %v", section, err)
		}
	}

	invalidCases := []struct {
		name    string
		section Section
		want    error
	}{
		{name: "negative level", section: Section{Level: -1}, want: ErrInvalidSectionLevel},
		{name: "level too high", section: Section{Level: 7}, want: ErrInvalidSectionLevel},
		{name: "preamble heading", section: Section{Level: 0, Heading: "bad"}, want: ErrInvalidHeading},
		{name: "heading newline", section: Section{Level: 1, Heading: "a\nb"}, want: ErrInvalidHeading},
		{name: "heading carriage return", section: Section{Level: 1, Heading: "a\rb"}, want: ErrInvalidHeading},
		{name: "heading invalid UTF-8", section: Section{Level: 1, Heading: string([]byte{0xff})}, want: ErrInvalidUTF8},
		{name: "heading NUL", section: Section{Level: 1, Heading: "a\x00b"}, want: ErrNullByte},
		{name: "body invalid UTF-8", section: Section{Level: 1, BodyMarkdown: string([]byte{0xff})}, want: ErrInvalidUTF8},
		{name: "body NUL", section: Section{Level: 1, BodyMarkdown: "a\x00b"}, want: ErrNullByte},
		{name: "section too large", section: Section{Level: 1, Heading: "H", BodyMarkdown: strings.Repeat("a", MaxSectionBytes)}, want: ErrSectionTooLarge},
	}
	for _, testCase := range invalidCases {
		t.Run(testCase.name, func(t *testing.T) {
			err := ValidateSection(testCase.section)
			if !errors.Is(err, testCase.want) {
				t.Fatalf("expected %v, got %v", testCase.want, err)
			}
		})
	}
}

func TestValidateSections(t *testing.T) {
	if err := ValidateSections([]Section{}); err != nil {
		t.Fatalf("empty sections should be valid: %v", err)
	}

	tooMany := make([]Section, MaxSections+1)
	for index := range tooMany {
		tooMany[index] = Section{Level: 1, Heading: "H"}
	}
	if err := ValidateSections(tooMany); !errors.Is(err, ErrTooManySections) {
		t.Fatalf("expected ErrTooManySections, got %v", err)
	}

	if err := ValidateSections([]Section{{Level: 9}}); !errors.Is(err, ErrInvalidSectionLevel) {
		t.Fatalf("expected section validation error, got %v", err)
	}

	largeSections := make([]Section, 5)
	for index := range largeSections {
		largeSections[index] = Section{Level: 1, Heading: "H", BodyMarkdown: strings.Repeat("a", 30*1024)}
	}
	if err := ValidateSections(largeSections); !errors.Is(err, ErrDocumentTooLarge) {
		t.Fatalf("expected ErrDocumentTooLarge, got %v", err)
	}
}

func TestRenderMarkdown(t *testing.T) {
	rendered, err := RenderMarkdown(nil)
	if err != nil || rendered != "" {
		t.Fatalf("expected empty render, got %q err=%v", rendered, err)
	}

	sections := []Section{
		{Level: 0},
		{Level: 0, BodyMarkdown: "Preamble"},
		{Level: 1, Heading: "Title", BodyMarkdown: "Body"},
		{Level: 2, Heading: "", BodyMarkdown: ""},
		{Level: 3, Heading: "Empty body"},
	}
	want := "Preamble\n\n# Title\n\nBody\n\n##\n\n### Empty body\n"
	rendered, err = RenderMarkdown(sections)
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}
	if rendered != want {
		t.Fatalf("rendered:\n%q\nwant:\n%q", rendered, want)
	}

	if _, err := RenderMarkdown([]Section{{Level: 9}}); !errors.Is(err, ErrInvalidSectionLevel) {
		t.Fatalf("expected ErrInvalidSectionLevel, got %v", err)
	}
}

func TestValidateDocument(t *testing.T) {
	if err := ValidateDocument(Document{}); err != nil {
		t.Fatalf("revision zero document should be valid: %v", err)
	}
	if err := ValidateDocument(Document{
		Revision:          2,
		SubmittedRevision: intPtr(2),
		Sections:          []Section{{Level: 1, Heading: "H", BodyMarkdown: "Body"}},
	}); err != nil {
		t.Fatalf("valid document rejected: %v", err)
	}
	if err := ValidateDocument(Document{Revision: -1}); !errors.Is(err, ErrInvalidRevision) {
		t.Fatalf("expected ErrInvalidRevision, got %v", err)
	}
	if err := ValidateDocument(Document{SubmittedRevision: intPtr(-1)}); !errors.Is(err, ErrInvalidRevision) {
		t.Fatalf("expected ErrInvalidRevision, got %v", err)
	}
	if err := ValidateDocument(Document{ApprovedRevision: intPtr(-1)}); !errors.Is(err, ErrInvalidRevision) {
		t.Fatalf("expected ErrInvalidRevision, got %v", err)
	}
	if err := ValidateDocument(Document{Sections: []Section{{Level: 7}}}); !errors.Is(err, ErrInvalidSectionLevel) {
		t.Fatalf("expected section validation error, got %v", err)
	}
}

func TestDocumentHelpers(t *testing.T) {
	if (Document{}).HasContent() {
		t.Fatal("empty document should not have content")
	}
	if (Document{Sections: []Section{{Level: 0, BodyMarkdown: " \n\t"}}}).HasContent() {
		t.Fatal("whitespace-only document should not have content")
	}
	if !(Document{Sections: []Section{{Level: 1, Heading: "H"}}}).HasContent() {
		t.Fatal("heading-only document should have content")
	}
	if !(Document{Sections: []Section{{Level: 0, BodyMarkdown: "text"}}}).HasContent() {
		t.Fatal("body document should have content")
	}

	document := Document{Sections: []Section{{Level: 1, Heading: "Title", BodyMarkdown: "Body"}}}
	markdown, err := document.Markdown()
	if err != nil || markdown != "# Title\n\nBody\n" {
		t.Fatalf("unexpected markdown %q err=%v", markdown, err)
	}
	if _, err := (Document{Sections: []Section{{Level: 7}}}).Markdown(); !errors.Is(err, ErrInvalidSectionLevel) {
		t.Fatalf("expected ErrInvalidSectionLevel, got %v", err)
	}

	if got := (Document{Revision: 1, SubmittedRevision: intPtr(1)}).ReviewState(Draft); got != ReviewInReview {
		t.Fatalf("expected in_review, got %q", got)
	}
}
