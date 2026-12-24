package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Writer renders backend payloads for the selected output mode. The CLI
// application returns raw JSON bytes from the gateway; presentation concerns
// (pretty printing, compact human renders, markdown extraction and receipt
// lines) stay isolated here so the coordinator and transport layers never
// format output. JSON mode always prints a single valid JSON payload as
// received from the backend, while human mode derives compact views.
type Writer struct {
	mode string
	out  io.Writer
}

func New(mode string, out io.Writer) *Writer { return &Writer{mode: mode, out: out} }

func (w *Writer) Print(payload []byte) error {
	if len(payload) == 0 {
		return nil
	}
	if w.mode == "json" {
		_, err := fmt.Fprintln(w.out, string(payload))
		return err
	}
	var value any
	if err := json.Unmarshal(payload, &value); err != nil {
		_, err := fmt.Fprintln(w.out, string(payload))
		return err
	}
	pretty, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		_, err := fmt.Fprintln(w.out, string(payload))
		return err
	}
	_, err = fmt.Fprintln(w.out, string(pretty))
	return err
}

type documentSectionView struct {
	ID           string `json:"id"`
	Position     int    `json:"position"`
	Level        int    `json:"level"`
	Heading      string `json:"heading"`
	BodyMarkdown string `json:"body_markdown"`
}

type documentView struct {
	PlanID      string                `json:"plan_id"`
	Revision    int                   `json:"revision"`
	ReviewState string                `json:"review_state"`
	Markdown    string                `json:"markdown"`
	Sections    []documentSectionView `json:"sections"`
}

type receiptView struct {
	Revision  int    `json:"revision"`
	SectionID string `json:"section_id"`
}

type feedbackView struct {
	ID             string  `json:"id"`
	Revision       int     `json:"revision"`
	SectionID      *string `json:"section_id"`
	SectionHeading string  `json:"section_heading"`
	Excerpt        string  `json:"excerpt"`
	Comment        string  `json:"comment"`
	Status         string  `json:"status"`
	ResolutionNote string  `json:"resolution_note"`
	AddressedBy    string  `json:"addressed_by"`
}

type feedbackListView struct {
	Items []feedbackView `json:"items"`
}

func (w *Writer) PrintOutline(payload []byte) error {
	if len(payload) == 0 {
		return nil
	}
	if w.mode == "json" {
		return w.Print(payload)
	}
	var doc documentView
	if err := json.Unmarshal(payload, &doc); err != nil {
		return w.Print(payload)
	}
	if _, err := fmt.Fprintf(w.out, "revision: %d review_state: %s sections: %d\n", doc.Revision, doc.ReviewState, len(doc.Sections)); err != nil {
		return err
	}
	for _, section := range doc.Sections {
		if _, err := fmt.Fprintf(w.out, "- %s level=%d bytes=%d heading=%q\n", section.ID, section.Level, len(section.BodyMarkdown), section.Heading); err != nil {
			return err
		}
	}
	return nil
}

func (w *Writer) PrintDocument(payload []byte, sectionID string) error {
	if len(payload) == 0 {
		return nil
	}
	if w.mode == "json" {
		if sectionID == "" {
			return w.Print(payload)
		}
		return w.printDocumentSectionJSON(payload, sectionID)
	}
	var doc documentView
	if err := json.Unmarshal(payload, &doc); err != nil {
		return w.Print(payload)
	}
	if sectionID == "" {
		return w.writeMarkdown(doc.Markdown)
	}
	var selected *documentSectionView
	for index := range doc.Sections {
		if doc.Sections[index].ID == sectionID {
			selected = &doc.Sections[index]
			break
		}
	}
	if selected == nil {
		return fmt.Errorf("section %q not found in document", sectionID)
	}
	return w.writeMarkdown(renderSectionMarkdown(*selected))
}

func (w *Writer) printDocumentSectionJSON(payload []byte, sectionID string) error {
	var doc map[string]any
	if err := json.Unmarshal(payload, &doc); err != nil {
		return w.Print(payload)
	}
	rawSections, _ := doc["sections"].([]any)
	filtered := make([]any, 0, 1)
	var selectedMarkdown string
	found := false
	for _, raw := range rawSections {
		section, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		id, _ := section["id"].(string)
		if id != sectionID {
			continue
		}
		found = true
		filtered = append(filtered, section)
		selectedMarkdown = renderSectionMapMarkdown(section)
		break
	}
	if !found {
		return fmt.Errorf("section %q not found in document", sectionID)
	}
	doc["sections"] = filtered
	doc["markdown"] = selectedMarkdown
	encoded, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	return w.Print(encoded)
}

func renderSectionMarkdown(section documentSectionView) string {
	return renderSectionParts(section.Level, section.Heading, section.BodyMarkdown)
}

func renderSectionMapMarkdown(section map[string]any) string {
	level := 0
	if value, ok := section["level"].(float64); ok {
		level = int(value)
	}
	heading, _ := section["heading"].(string)
	body, _ := section["body_markdown"].(string)
	return renderSectionParts(level, heading, body)
}

func renderSectionParts(level int, heading, body string) string {
	if level <= 0 {
		return body
	}
	rendered := strings.Repeat("#", level)
	if heading != "" {
		rendered += " " + heading
	}
	if body == "" {
		return rendered
	}
	return rendered + "\n\n" + body
}

func (w *Writer) writeMarkdown(markdown string) error {
	if markdown == "" {
		return nil
	}
	if !strings.HasSuffix(markdown, "\n") {
		markdown += "\n"
	}
	_, err := io.WriteString(w.out, markdown)
	return err
}

func (w *Writer) PrintReceipt(payload []byte) error {
	if len(payload) == 0 {
		return nil
	}
	if w.mode == "json" {
		return w.Print(payload)
	}
	var receipt receiptView
	if err := json.Unmarshal(payload, &receipt); err != nil {
		return w.Print(payload)
	}
	if _, err := fmt.Fprintf(w.out, "revision: %d\n", receipt.Revision); err != nil {
		return err
	}
	if receipt.SectionID != "" {
		_, err := fmt.Fprintf(w.out, "section: %s\n", receipt.SectionID)
		return err
	}
	return nil
}

func (w *Writer) PrintFeedbackList(payload []byte) error {
	if len(payload) == 0 {
		return nil
	}
	if w.mode == "json" {
		return w.Print(payload)
	}
	var list feedbackListView
	if err := json.Unmarshal(payload, &list); err != nil {
		return w.Print(payload)
	}
	if _, err := fmt.Fprintf(w.out, "feedback: %d\n", len(list.Items)); err != nil {
		return err
	}
	for _, item := range list.Items {
		if _, err := fmt.Fprintln(w.out, "- "+formatFeedback(item)); err != nil {
			return err
		}
	}
	return nil
}

func (w *Writer) PrintFeedbackItem(payload []byte) error {
	if len(payload) == 0 {
		return nil
	}
	if w.mode == "json" {
		return w.Print(payload)
	}
	var item feedbackView
	if err := json.Unmarshal(payload, &item); err != nil {
		return w.Print(payload)
	}
	_, err := fmt.Fprintln(w.out, formatFeedback(item))
	return err
}

func formatFeedback(item feedbackView) string {
	section := "-"
	if item.SectionID != nil && *item.SectionID != "" {
		section = *item.SectionID
	}
	line := fmt.Sprintf("%s status=%s section=%s revision=%d excerpt=%q comment=%q note=%q",
		item.ID, item.Status, section, item.Revision, shorten(item.Excerpt, 40), item.Comment, item.ResolutionNote)
	if item.AddressedBy != "" {
		line += fmt.Sprintf(" addressed_by=%q", item.AddressedBy)
	}
	return line
}

func shorten(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit]) + "..."
}
