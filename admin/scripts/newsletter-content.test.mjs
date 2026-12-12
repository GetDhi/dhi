import { test } from "node:test";
import assert from "node:assert/strict";
import { newsletterFromEntry, newsletterPreview } from "../src/lib/newsletter/content.ts";

test("entry titles are escaped while existing HTML content is preserved", () => {
  assert.deepEqual(
    newsletterFromEntry(
      { title: 'A <script> & "title"', body: "<p>Message</p>" },
      "Fallback",
      () => {
        throw Error("Unexpected rich text");
      },
    ),
    {
      subject: 'A <script> & "title"',
      html: "<h1>A &lt;script&gt; &amp; &quot;title&quot;</h1>\n<p>Message</p>",
    },
  );
});

test("canonical rich text is rendered instead of converted to an object string", () => {
  const document = {
    version: 1,
    type: "doc",
    children: [{ type: "paragraph", children: [{ type: "text", text: "Rich message" }] }],
  };
  const result = newsletterFromEntry({ name: "Issue", body: document }, "Fallback", (value) => {
    assert.equal(value, document);
    return "<p>Rich message</p>";
  });
  assert.equal(result.html, "<h1>Issue</h1>\n<p>Rich message</p>");
  assert.ok(!result.html.includes("[object Object]"));
});

test("missing body fields fall back to content and excerpt without empty objects", () => {
  assert.equal(
    newsletterFromEntry(
      { body: { type: "doc", children: [] }, excerpt: "Excerpt" },
      "Fallback",
      () => "",
    ).html,
    "<h1>Fallback</h1>\nExcerpt",
  );
});

test("preview includes a restrictive policy before supplied markup", () => {
  const preview = newsletterPreview("<script>parent.compromised=true</script>");
  assert.ok(preview.indexOf("Content-Security-Policy") < preview.indexOf("<script>"));
  assert.ok(preview.includes("default-src 'none'"));
  assert.ok(preview.includes("form-action 'none'"));
});
