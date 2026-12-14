// Shared article structure used by appearance samples and the seeded demo.
package blogsamples

import "dhi/internal/document"

// FormattingContent supplies topic-specific copy without duplicating the
// document structure used to exercise publication formatting.
type FormattingContent struct {
	Introduction, Quote, Citation              string
	Bullets, Steps, Checklist                  []string
	CodeLanguage, Code                         string
	Table                                      [][]string
	ImageID, ImageAlt, ImageCaption            string
	LeftTitle, LeftBody, RightTitle, RightBody string
}

func DefaultFormattingContent() FormattingContent {
	return FormattingContent{
		Introduction: "Good typography makes room for the words. This article brings together the elements a publication uses every day, from a short note to a longer essay.",
		Quote:        "The best starting point is a clear idea, given enough space to be understood.",
		Citation:     "The sample editorial team",
		Bullets:      []string{"Notice the details around you.", "Keep one useful thought from the day.", "Return to it with fresh eyes."},
		Steps:        []string{"Choose a question.", "Gather a few perspectives.", "Share what you discover."},
		Checklist:    []string{"Write a first draft.", "Read it aloud.", "Leave time for another pass."},
		CodeLanguage: "javascript",
		Code:         "const publication = {\n  title: \"A place for ideas\",\n  open: true\n};\n\nconsole.log(publication.title);",
		Table:        [][]string{{"Format", "Purpose", "Length"}, {"Note", "Capture an observation", "A few paragraphs"}, {"Essay", "Develop an idea", "A longer read"}, {"Interview", "Explore a perspective", "A conversation"}},
		ImageID:      "sample-horizon.svg",
		ImageAlt:     "Layered blue hills beneath a pale morning sky.",
		ImageCaption: "A quiet horizon. Sample illustration included with the blog examples.",
		LeftTitle:    "A closer look", LeftBody: "Related ideas can sit alongside one another on a wide screen.",
		RightTitle: "Room to read", RightBody: "On a phone, the columns become a single reading flow.",
	}
}

// FormattingGuide returns a fresh, editable document for the given copy.
func FormattingGuide(copy FormattingContent) map[string]any {
	rows := make([]document.Node, 0, len(copy.Table))
	for _, values := range copy.Table {
		rows = append(rows, row(values...))
	}
	return doc(
		paragraph(copy.Introduction),
		heading(2, "Words with emphasis"),
		document.Node{Type: "paragraph", Children: []document.Node{text("A paragraph can contain "), {Type: "text", Text: "bold ideas", Attrs: map[string]any{"bold": true}}, text(", "), {Type: "text", Text: "a quieter emphasis", Attrs: map[string]any{"italic": true}}, text(", and an inline "), {Type: "text", Text: "code example", Attrs: map[string]any{"code": true}}, text(" without interrupting the reading rhythm.")}},
		document.Node{Type: "paragraph", Children: []document.Node{{Type: "text", Text: "Jump to the checklist", Attrs: map[string]any{"href": "#sample-checklist"}}, text(" to try an in-page link, or follow the article links to explore the publication.")}},
		heading(2, "A thought worth keeping"),
		document.Node{Type: "quote", Attrs: map[string]any{"citation": copy.Citation}, Children: []document.Node{text(copy.Quote)}},
		heading(2, "Lists and steps"), list("unordered", copy.Bullets...),
		list("ordered", copy.Steps...),
		document.Node{Type: "heading", ID: "sample-checklist", Attrs: map[string]any{"level": 3}, Children: []document.Node{text("A small checklist")}},
		list("checklist", copy.Checklist...),
		heading(2, "Code that stays readable"),
		document.Node{Type: "code", Attrs: map[string]any{"language": copy.CodeLanguage}, Children: []document.Node{text(copy.Code)}},
		heading(2, "A simple comparison"),
		document.Node{Type: "table", Attrs: map[string]any{"has_header": true}, Children: rows},
		heading(2, "Images and captions"),
		document.Node{Type: "image", Attrs: map[string]any{"asset_id": copy.ImageID, "alt": copy.ImageAlt, "caption": copy.ImageCaption}},
		heading(2, "Side by side"),
		document.Node{Type: "grid", Children: []document.Node{{Type: "gridColumn", Children: []document.Node{heading(3, copy.LeftTitle), paragraph(copy.LeftBody)}}, {Type: "gridColumn", Children: []document.Node{heading(3, copy.RightTitle), paragraph(copy.RightBody)}}}},
		document.Node{Type: "divider"}, heading(4, "A smaller heading"), paragraph("Short sections need the same care as long ones."), heading(5, "A useful detail"), paragraph("Keep the hierarchy clear, even when several heading levels appear."), heading(6, "One final note"), paragraph("These examples are yours to edit, publish, or remove."),
	)
}
