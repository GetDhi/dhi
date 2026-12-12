import type { Subscriber } from "../api/communications";

export function subscribersCsv(subscribers: Subscriber[]): string {
  const columns = ["email", "name", "status", "subscribed_at", "unsubscribed_at"] as const;
  const quote = (value: string) => `"${value.replaceAll('"', '""')}"`;
  return (
    [
      columns.join(","),
      ...subscribers.map((subscriber) =>
        columns.map((column) => quote(subscriber[column] ?? "")).join(","),
      ),
    ].join("\r\n") + "\r\n"
  );
}
