package plan

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	MaxDocumentBytes = 128 * 1024
	MaxSectionBytes  = 32 * 1024
	MaxSections      = 100
)

var (
	ErrInvalidUTF8         = errors.New("markdown must be valid UTF-8")
	ErrNullByte            = errors.New("markdown must not contain NUL bytes")
	ErrDocumentTooLarge    = errors.New("document exceeds maximum size")
	ErrSectionTooLarge     = errors.New("section exceeds maximum size")
	ErrTooManySections     = errors.New("document has too many sections")
	ErrInvalidSectionLevel = errors.New("section level must be between 0 and 6")
	ErrInvalidHeading      = errors.New("section heading must be empty for preamble and must not contain line breaks")
	ErrInvalidRevision     = errors.New("revision must not be negative")
)

type ReviewState string

const (
	ReviewPlanning ReviewState = "planning"
	ReviewInReview ReviewState = "in_review"
	ReviewApproved ReviewState = "approved"
)

func (s ReviewState) Valid() bool {
	return s == ReviewPlanning || s == ReviewInReview || s == ReviewApproved
}

type Section struct {
	ID           string
	Position     int
	Level        int
	Heading      string
	BodyMarkdown string
}

type Document struct {
	PlanID            string
	Revision          int
	SubmittedRevision *int
	ApprovedRevision  *int
	UpdatedBy         string
	Sections          []Section
}

// HasContent reports whether any section has a heading or body text.
func (d Document) HasContent() bool {
	for _, section := range d.Sections {
		if strings.TrimSpace(section.Heading) != "" || strings.TrimSpace(section.BodyMarkdown) != "" {
			return true
		}
	}
	return false
}

// ReviewState derives the review cycle of the document for the plan status.
func (d Document) ReviewState(status Status) ReviewState {
	return DeriveReviewState(status, d.Revision, d.SubmittedRevision, d.ApprovedRevision)
}

// Markdown composes the document sections into canonical markdown.
func (d Document) Markdown() (string, error) {
	return RenderMarkdown(d.Sections)
}

// ParseMarkdown splits canonical markdown into sections. ATX headings outside
// fenced code blocks start sections; content before the first heading becomes a
// level-0 preamble section. Section IDs are intentionally left empty because IDs
// are generated outside the domain.
func ParseMarkdown(markdown string) ([]Section, error) {
	if err := validateText(markdown); err != nil {
		return nil, err
	}
	if len(markdown) > MaxDocumentBytes {
		return nil, ErrDocumentTooLarge
	}
	sections := parseSections(normalizeNewlines(markdown))
	if err := ValidateSections(sections); err != nil {
		return nil, err
	}
	return sections, nil
}

// RenderMarkdown composes sections into deterministic canonical markdown.
func RenderMarkdown(sections []Section) (string, error) {
	if err := ValidateSections(sections); err != nil {
		return "", err
	}
	return composeMarkdown(sections), nil
}

// ValidateSection checks a single section against domain invariants and limits.
func ValidateSection(section Section) error {
	if section.Level < 0 || section.Level > 6 {
		return fmt.Errorf("%w: got %d", ErrInvalidSectionLevel, section.Level)
	}
	if err := validateText(section.Heading); err != nil {
		return err
	}
	if err := validateText(section.BodyMarkdown); err != nil {
		return err
	}
	if strings.ContainsAny(section.Heading, "\r\n") || (section.Level == 0 && section.Heading != "") {
		return ErrInvalidHeading
	}
	if len(renderSection(section)) > MaxSectionBytes {
		return ErrSectionTooLarge
	}
	return nil
}

// ValidateSections checks section count, individual sections and total size.
func ValidateSections(sections []Section) error {
	if len(sections) > MaxSections {
		return fmt.Errorf("%w: got %d", ErrTooManySections, len(sections))
	}
	for _, section := range sections {
		if err := ValidateSection(section); err != nil {
			return err
		}
	}
	if len(composeMarkdown(sections)) > MaxDocumentBytes {
		return ErrDocumentTooLarge
	}
	return nil
}

// ValidateDocument checks document metadata revisions and its sections.
func ValidateDocument(document Document) error {
	if document.Revision < 0 {
		return ErrInvalidRevision
	}
	if document.SubmittedRevision != nil && *document.SubmittedRevision < 0 {
		return ErrInvalidRevision
	}
	if document.ApprovedRevision != nil && *document.ApprovedRevision < 0 {
		return ErrInvalidRevision
	}
	return ValidateSections(document.Sections)
}

func validateText(value string) error {
	if !utf8.ValidString(value) {
		return ErrInvalidUTF8
	}
	if strings.IndexByte(value, 0) >= 0 {
		return ErrNullByte
	}
	return nil
}

func normalizeNewlines(value string) string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	return strings.ReplaceAll(value, "\r", "\n")
}

type codeFence struct {
	char   byte
	length int
}

func parseSections(markdown string) []Section {
	if markdown == "" {
		return []Section{}
	}
	lines := strings.Split(markdown, "\n")
	sections := make([]Section, 0)
	var preamble []string
	var current *Section
	var currentLines []string
	var activeFence *codeFence

	appendLine := func(line string) {
		if current != nil {
			currentLines = append(currentLines, line)
			return
		}
		preamble = append(preamble, line)
	}
	flushPreamble := func() {
		body := trimBlankLines(preamble)
		if body != "" {
			sections = append(sections, Section{
				Position:     len(sections),
				Level:        0,
				BodyMarkdown: body,
			})
		}
		preamble = nil
	}
	flushCurrent := func() {
		current.BodyMarkdown = trimBlankLines(currentLines)
		current.Position = len(sections)
		sections = append(sections, *current)
		current = nil
		currentLines = nil
	}

	for _, line := range lines {
		if activeFence != nil {
			if isClosingFence(line, *activeFence) {
				activeFence = nil
			}
			appendLine(line)
			continue
		}
		if opening, ok := parseOpeningFence(line); ok {
			activeFence = &opening
			appendLine(line)
			continue
		}
		if level, heading, ok := parseATXHeading(line); ok {
			if current != nil {
				flushCurrent()
			} else {
				flushPreamble()
			}
			current = &Section{Level: level, Heading: heading}
			continue
		}
		appendLine(line)
	}
	if current != nil {
		flushCurrent()
	} else {
		flushPreamble()
	}
	return sections
}

func trimBlankLines(lines []string) string {
	start := 0
	for start < len(lines) && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	end := len(lines)
	for end > start && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	return strings.Join(lines[start:end], "\n")
}

func parseOpeningFence(line string) (codeFence, bool) {
	rest, ok := stripUpToThreeSpaces(line)
	if !ok || len(rest) < 3 {
		return codeFence{}, false
	}
	char := rest[0]
	if char != '`' && char != '~' {
		return codeFence{}, false
	}
	length := 0
	for length < len(rest) && rest[length] == char {
		length++
	}
	if length < 3 {
		return codeFence{}, false
	}
	if char == '`' && strings.IndexByte(rest[length:], '`') >= 0 {
		return codeFence{}, false
	}
	return codeFence{char: char, length: length}, true
}

func isClosingFence(line string, active codeFence) bool {
	rest, ok := stripUpToThreeSpaces(line)
	if !ok {
		return false
	}
	length := 0
	for length < len(rest) && rest[length] == active.char {
		length++
	}
	if length < active.length {
		return false
	}
	return strings.Trim(rest[length:], " \t") == ""
}

func stripUpToThreeSpaces(line string) (string, bool) {
	index := 0
	for index < len(line) && index < 3 && line[index] == ' ' {
		index++
	}
	if index < len(line) && line[index] == ' ' {
		return "", false
	}
	return line[index:], true
}

func parseATXHeading(line string) (int, string, bool) {
	level := 0
	for level < len(line) && line[level] == '#' {
		level++
	}
	if level < 1 || level > 6 {
		return 0, "", false
	}
	if level < len(line) && line[level] != ' ' && line[level] != '\t' {
		return 0, "", false
	}
	heading := trimClosingHashes(strings.TrimSpace(line[level:]))
	return level, heading, true
}

func trimClosingHashes(value string) string {
	end := len(value)
	for end > 0 && value[end-1] == '#' {
		end--
	}
	if end == len(value) {
		return value
	}
	if end == 0 {
		return ""
	}
	if value[end-1] != ' ' && value[end-1] != '\t' {
		return value
	}
	return strings.TrimRight(value[:end], " \t")
}

func renderSection(section Section) string {
	if section.Level == 0 {
		return section.BodyMarkdown
	}
	heading := strings.Repeat("#", section.Level)
	if section.Heading != "" {
		heading += " " + section.Heading
	}
	if section.BodyMarkdown == "" {
		return heading
	}
	return heading + "\n\n" + section.BodyMarkdown
}

func composeMarkdown(sections []Section) string {
	chunks := make([]string, 0, len(sections))
	for _, section := range sections {
		chunk := renderSection(section)
		if chunk == "" {
			continue
		}
		chunks = append(chunks, chunk)
	}
	if len(chunks) == 0 {
		return ""
	}
	return strings.Join(chunks, "\n\n") + "\n"
}
