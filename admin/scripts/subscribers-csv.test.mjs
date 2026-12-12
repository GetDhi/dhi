import { test } from "node:test";
import assert from "node:assert/strict";
import { subscribersCsv } from "../src/lib/subscribers/csv.ts";

test("CSV preserves quotes, commas, newlines and UTC instants", () => {
  const csv = subscribersCsv([
    {
      id: "one",
      space_id: "demo",
      email: "reader@example.com",
      name: 'Reader, "One"\nSecond line',
      status: "unsubscribed",
      subscribed_at: "2026-12-12T08:00:00Z",
      unsubscribed_at: "2026-12-13T09:00:00Z",
    },
  ]);
  assert.equal(
    csv,
    'email,name,status,subscribed_at,unsubscribed_at\r\n"reader@example.com","Reader, ""One""\nSecond line","unsubscribed","2026-12-12T08:00:00Z","2026-12-13T09:00:00Z"\r\n',
  );
});

test("active exports leave unsubscribe date empty", () => {
  assert.ok(
    subscribersCsv([
      {
        email: "reader@example.com",
        name: "",
        status: "active",
        subscribed_at: "2026-12-12T08:00:00Z",
      },
    ]).endsWith(',""\r\n'),
  );
});
