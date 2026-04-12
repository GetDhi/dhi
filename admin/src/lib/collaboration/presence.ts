import type { PresenceUser } from "$lib/api/collaboration";

export type CollaborationActivityMode = "entry" | "write" | "source" | "review" | "compare";
export type CollaborationActivityCountKey = "review" | "compare" | "source" | "write" | "entry";

export interface CollaborationActivityCount {
  key: CollaborationActivityCountKey;
  label: string;
  count: number;
}

export function collaborationActivityMode(user: PresenceUser): CollaborationActivityMode {
  switch ((user.activity_kind ?? "").trim()) {
    case "review_thread":
    case "review_field":
      return "review";
    case "compare_field":
      return "compare";
    case "source_field":
      return "source";
    case "write_field":
      return "write";
    default:
      return user.workspace === "review"
        ? "review"
        : user.workspace === "structured"
          ? "entry"
          : "write";
  }
}

export function collaborationActivityLabel(user: PresenceUser): string {
  switch ((user.activity_kind ?? "").trim()) {
    case "review_thread":
      return "Reviewing thread";
    case "review_field":
      return "Reviewing field";
    case "compare_field":
      return "Comparing field";
    case "source_field":
      return "Editing source";
    case "write_field":
      return "Writing";
    default:
      return user.workspace === "review"
        ? "Reviewing"
        : user.workspace === "structured"
          ? "Editing fields"
          : "Editing";
  }
}

function activityPriority(user: PresenceUser): number {
  switch (collaborationActivityMode(user)) {
    case "review":
      return 5;
    case "compare":
      return 4;
    case "source":
      return 3;
    case "write":
      return 2;
    default:
      return 1;
  }
}

export function leadCollaborator(users: PresenceUser[]): PresenceUser | null {
  return [...users].sort((left, right) => {
    const priorityDiff = activityPriority(right) - activityPriority(left);
    if (priorityDiff !== 0) return priorityDiff;
    return new Date(right.last_seen).getTime() - new Date(left.last_seen).getTime();
  })[0] ?? null;
}

export function collaborationActivityCounts(users: PresenceUser[]): CollaborationActivityCount[] {
  const counts: Record<CollaborationActivityCountKey, number> = {
    review: 0,
    compare: 0,
    source: 0,
    write: 0,
    entry: 0,
  };

  for (const user of users) {
    counts[collaborationActivityMode(user)] += 1;
  }

  return [
    { key: "review" as const, label: "Reviewing", count: counts.review },
    { key: "compare" as const, label: "Comparing", count: counts.compare },
    { key: "source" as const, label: "Source", count: counts.source },
    { key: "write" as const, label: "Writing", count: counts.write },
    { key: "entry" as const, label: "Editing fields", count: counts.entry },
  ].filter((item) => item.count > 0);
}

export function collaborationEntryHref(
  collectionName: string,
  entryId: string,
  user: PresenceUser | null | undefined,
): string {
  if (!user) return `/content/${collectionName}/${entryId}`;

  const params = new URLSearchParams();
  if (user.field_name?.trim()) params.set("collab_field", user.field_name.trim());
  if (user.locale?.trim()) params.set("collab_locale", user.locale.trim());
  params.set("collab_open", "1");

  switch (collaborationActivityMode(user)) {
    case "source":
      params.set("collab_mode", "source");
      break;
    case "review":
      params.set("open_review", "1");
      if (user.field_name?.trim()) params.set("review_field", user.field_name.trim());
      if (user.thread_id?.trim()) params.set("review_thread", user.thread_id.trim());
      break;
    case "compare":
      params.set("open_review", "1");
      params.set("review_compare", "live");
      if (user.field_name?.trim()) {
        params.set("review_field", user.field_name.trim());
        params.set("compare_field", user.field_name.trim());
      }
      break;
    default:
      break;
  }

  const query = params.toString();
  return query ? `/content/${collectionName}/${entryId}?${query}` : `/content/${collectionName}/${entryId}`;
}
