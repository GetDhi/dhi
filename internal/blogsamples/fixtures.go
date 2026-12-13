// Package blogsamples provides optional, topic-neutral publication examples.
package blogsamples

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"dhi/internal/content"
	"dhi/internal/document"
	"dhi/internal/schema"
)

type Example struct {
	Collection, Slug string
	Data             map[string]any
}

func text(s string) document.Node { return document.Node{Type: "text", Text: s} }
func paragraph(s string) document.Node {
	return document.Node{Type: "paragraph", Children: []document.Node{text(s)}}
}
func heading(level int, s string) document.Node {
	return document.Node{Type: "heading", Attrs: map[string]any{"level": level}, Children: []document.Node{text(s)}}
}
func doc(nodes ...document.Node) map[string]any {
	raw, _ := json.Marshal(document.Document{Type: "doc", Version: 1, Children: nodes})
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	return out
}

func list(style string, items ...string) document.Node {
	nodes := []document.Node{}
	for i, s := range items {
		nodes = append(nodes, document.Node{Type: "listItem", Attrs: map[string]any{"checked": i < 2}, Children: []document.Node{paragraph(s)}})
	}
	return document.Node{Type: "list", Attrs: map[string]any{"style": style}, Children: nodes}
}
func cell(s string) document.Node {
	return document.Node{Type: "tableCell", Children: []document.Node{paragraph(s)}}
}
func row(values ...string) document.Node {
	cells := []document.Node{}
	for _, s := range values {
		cells = append(cells, cell(s))
	}
	return document.Node{Type: "tableRow", Children: cells}
}

// Definitions returns fresh documents so callers may replace asset/relation IDs.
func Definitions() []Example {
	gallery := doc(
		paragraph("Good typography makes room for the words. This article brings together the elements a publication uses every day, from a short note to a longer essay."),
		heading(2, "Words with emphasis"),
		document.Node{Type: "paragraph", Children: []document.Node{text("A paragraph can contain "), {Type: "text", Text: "bold ideas", Attrs: map[string]any{"bold": true}}, text(", "), {Type: "text", Text: "a quieter emphasis", Attrs: map[string]any{"italic": true}}, text(", and an inline "), {Type: "text", Text: "code example", Attrs: map[string]any{"code": true}}, text(" without interrupting the reading rhythm.")}},
		document.Node{Type: "paragraph", Children: []document.Node{{Type: "text", Text: "Jump to the checklist", Attrs: map[string]any{"href": "#sample-checklist"}}, text(" to try an in-page link, or follow the article links to explore the publication.")}},
		heading(2, "A thought worth keeping"),
		document.Node{Type: "quote", Attrs: map[string]any{"citation": "The sample editorial team"}, Children: []document.Node{text("The best starting point is a clear idea, given enough space to be understood.")}},
		heading(2, "Lists and steps"), list("unordered", "Notice the details around you.", "Keep one useful thought from the day.", "Return to it with fresh eyes."),
		list("ordered", "Choose a question.", "Gather a few perspectives.", "Share what you discover."),
		document.Node{Type: "heading", ID: "sample-checklist", Attrs: map[string]any{"level": 3}, Children: []document.Node{text("A small checklist")}},
		list("checklist", "Write a first draft.", "Read it aloud.", "Leave time for another pass."),
		heading(2, "Code that stays readable"),
		document.Node{Type: "code", Attrs: map[string]any{"language": "javascript"}, Children: []document.Node{text("const publication = {\n  title: \"A place for ideas\",\n  open: true\n};\n\nconsole.log(publication.title);")}},
		heading(2, "A simple comparison"),
		document.Node{Type: "table", Attrs: map[string]any{"has_header": true}, Children: []document.Node{row("Format", "Purpose", "Length"), row("Note", "Capture an observation", "A few paragraphs"), row("Essay", "Develop an idea", "A longer read"), row("Interview", "Explore a perspective", "A conversation")}},
		heading(2, "Images and captions"),
		document.Node{Type: "image", Attrs: map[string]any{"asset_id": "sample-horizon.svg", "alt": "Layered blue hills beneath a pale morning sky.", "caption": "A quiet horizon. Sample illustration included with the blog examples."}},
		heading(2, "Side by side"),
		document.Node{Type: "grid", Children: []document.Node{{Type: "gridColumn", Children: []document.Node{heading(3, "A closer look"), paragraph("Related ideas can sit alongside one another on a wide screen.")}}, {Type: "gridColumn", Children: []document.Node{heading(3, "Room to read"), paragraph("On a phone, the columns become a single reading flow.")}}}},
		document.Node{Type: "divider"}, heading(4, "A smaller heading"), paragraph("Short sections need the same care as long ones."), heading(5, "A useful detail"), paragraph("Keep the hierarchy clear, even when several heading levels appear."), heading(6, "One final note"), paragraph("These examples are yours to edit, publish, or remove."),
	)
	return []Example{
		{"authors", "sample-alex-morgan", map[string]any{"name": "Alex Morgan", "slug": "sample-alex-morgan", "bio": "An observer of everyday life, interesting questions, and new possibilities."}},
		{"authors", "sample-jamie-lee", map[string]any{"name": "Jamie Lee", "slug": "sample-jamie-lee", "bio": "Writing about the ideas and experiences that connect us."}},
		{"topics", "sample-perspectives", map[string]any{"name": "Perspectives", "slug": "sample-perspectives", "description": "Essays, observations, and different ways of seeing."}},
		{"topics", "sample-notes", map[string]any{"name": "Notes", "slug": "sample-notes", "description": "Small discoveries and ideas worth returning to."}},
		{"posts", "sample-a-place-for-new-ideas", map[string]any{"title": "A place for new ideas", "slug": "sample-a-place-for-new-ideas", "excerpt": "Every publication begins with a question. Here is a little room to explore yours.", "featured": true, "featured_image": "sample-horizon.svg", "image_alt": "Layered blue hills beneath a pale morning sky.", "image_caption": "A new perspective, just beyond the horizon.", "authors": []string{"sample-alex-morgan"}, "topics": []string{"sample-perspectives"}, "body": doc(paragraph("Some ideas arrive fully formed. Others begin as a sentence in a notebook, a question on a walk, or a conversation that stays with us."), heading(2, "Begin with curiosity"), paragraph("A publication gives those beginnings somewhere to grow. It can be a record of a practice, a gathering of perspectives, or simply a place to pay closer attention."), document.Node{Type: "quote", Children: []document.Node{text("A good question is an invitation to look again.")}}, paragraph("Start with what interests you. The shape of the publication can follow."))}},
		{"posts", "sample-the-art-of-paying-attention", map[string]any{"title": "The art of paying attention", "slug": "sample-the-art-of-paying-attention", "excerpt": "An ordinary day can offer more than it first appears to.", "featured_image": "sample-studio.svg", "image_alt": "Warm sunlight and a simple architectural silhouette.", "authors": []string{"sample-jamie-lee"}, "topics": []string{"sample-notes"}, "body": doc(paragraph("Attention is a practice. It asks us to pause before reaching for an explanation and notice what is already there."), heading(2, "A slower pace"), paragraph("Look for the detail you would usually pass by: a change in the light, a familiar place seen from a different angle, a small gesture between strangers."), list("unordered", "Take a different route.", "Ask one more question.", "Write down something you noticed."))}},
		{"posts", "sample-formatting-guide", map[string]any{"title": "A guide to the details", "slug": "sample-formatting-guide", "excerpt": "Headings, lists, checkboxes, code, quotes, tables, and images, all in one reading experience.", "authors": []string{"sample-alex-morgan", "sample-jamie-lee"}, "topics": []string{"sample-notes"}, "body": gallery}},
		{"posts", "sample-room-for-a-longer-conversation", map[string]any{"title": "Room for a longer conversation", "slug": "sample-room-for-a-longer-conversation", "excerpt": "Some ideas deserve more than a quick answer.", "featured_image": "sample-shapes.svg", "image_alt": "Overlapping geometric shapes in muted coral and green.", "authors": []string{"sample-jamie-lee"}, "topics": []string{"sample-perspectives"}, "body": doc(paragraph(strings.Repeat("A conversation changes when we make room for a second thought. Listening closely can reveal the question beneath the question, and a shared experience can open a new direction. ", 5)), heading(2, "Making connections"), paragraph("A longer piece offers room for context, uncertainty, and the details that make an idea useful."), document.Node{Type: "quote", Attrs: map[string]any{"citation": "From the sample notebook"}, Children: []document.Node{text("Keep the conversation open long enough for something unexpected to emerge.")}})}},
		{"posts", "sample-a-note-for-tomorrow", map[string]any{"title": "A note for tomorrow", "slug": "sample-a-note-for-tomorrow", "excerpt": "A short post can still leave something to think about.", "authors": []string{"sample-alex-morgan"}, "topics": []string{"sample-notes"}, "body": doc(paragraph("Keep a little space for an unfinished thought. Write down the question, the detail, or the possibility you want to return to."), paragraph("Tomorrow may offer a different way to see it."))}},
		{"pages", "sample-about", map[string]any{"title": "About this publication", "slug": "sample-about", "body": doc(paragraph("A place for thoughtful writing, new perspectives, and the occasional useful discovery."), heading(2, "What you will find here"), paragraph("Notes, essays, and conversations that begin with curiosity. This sample page can become an introduction to your own publication."))}},
	}
}

var illustrations = map[string]string{
	"sample-horizon.svg": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1200 800"><rect width="1200" height="800" fill="#e6eee9"/><circle cx="910" cy="215" r="96" fill="#f1d6a0"/><path d="M0 510Q280 220 600 470T1200 410V800H0Z" fill="#8daea9"/><path d="M0 620Q300 400 660 650T1200 540V800H0Z" fill="#436d74"/><path d="M0 750Q440 550 850 760T1200 680V800H0Z" fill="#264c5a"/></svg>`,
	"sample-studio.svg":  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1200 800"><rect width="1200" height="800" fill="#eee5d6"/><circle cx="320" cy="260" r="170" fill="#dba977"/><path d="M600 800V310A210 210 0 0 1 1020 310V800Z" fill="#b7a18d"/><path d="M720 800V350A90 90 0 0 1 900 350V800Z" fill="#725f56"/><path d="M0 670 600 470V800H0Z" fill="#d0bb9e"/></svg>`,
	"sample-shapes.svg":  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1200 800"><rect width="1200" height="800" fill="#eee9e1"/><circle cx="450" cy="400" r="260" fill="#bc7770"/><path d="M540 160H970V680H540Z" fill="#56786c"/><path d="M540 160V640A260 260 0 0 0 540 160Z" fill="#354e4c"/></svg>`,
}

func Image(name string) (string, bool) { svg, ok := illustrations[name]; return svg, ok }

// Preview creates in-memory entries; no samples are published or stored.
func Preview(ctx context.Context, space schema.Space, base, locale string) ([]content.Entry, error) {
	entries := []content.Entry{}
	now := time.Now().UTC()
	for i, example := range Definitions() {
		entry := content.Entry{ID: example.Slug, Collection: example.Collection, Slug: example.Slug, Data: example.Data, Status: "published", Locale: locale, PublishedAt: &now, Rendered: map[string]string{}, PlainText: map[string]string{}}
		date := now.AddDate(0, 0, -i*3)
		entry.PublishedAt = &date
		if body, ok := entry.Data["body"]; ok {
			normalized, _, err := document.NormalizeValue(body, document.BuiltinNodeTypes())
			if err != nil {
				return nil, fmt.Errorf("sample document: %w", err)
			}
			html, err := document.RenderHTML(ctx, normalized, document.BuiltinNodeTypes(), func(_ context.Context, id string) (document.AssetRef, error) {
				if _, ok := Image(id); !ok {
					return document.AssetRef{}, fmt.Errorf("unknown sample image")
				}
				return document.AssetRef{URL: base + "/_themes/default/" + id, OriginalName: id}, nil
			})
			if err != nil {
				return nil, err
			}
			entry.Data["body"] = normalized
			entry.Rendered["body"] = html
			plain, _ := document.PlainText(normalized, document.BuiltinNodeTypes())
			entry.PlainText["body"] = plain
		}
		if name, ok := entry.Data["featured_image"].(string); ok {
			entry.PlainText["featured_image_url"] = base + "/_themes/default/" + name
		}
		entries = append(entries, entry)
	}
	return entries, nil
}
