export function statusActionLabel(value: string, label: string, currentStatus: string): string {
  switch (value) {
    case "draft":
      return currentStatus === "scheduled" ? "Cancel schedule" : "Move to draft";
    case "published":
      return "Publish now";
    case "archived":
      return "Archive";
    default:
      return `Set to ${label.toLowerCase()}`;
  }
}

export function statusLabel(value: string): string {
  const label = value.replaceAll("_", " ");
  return label.charAt(0).toUpperCase() + label.slice(1);
}
