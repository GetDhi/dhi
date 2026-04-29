import type {
  CollectionEditorLayout,
  CollectionEditorLayoutWidth,
  CollectionField,
} from "$lib/api/spaces";

export type EntryEditorFieldZone = "main" | "rail" | "advanced";
export type EntryEditorFieldWidth = CollectionEditorLayoutWidth;

export type EntryEditorLayoutField = {
  field: CollectionField;
  width: EntryEditorFieldWidth;
};

export type EntryEditorLayoutSection = {
  id: string;
  label: string;
  zone: EntryEditorFieldZone;
  fields: EntryEditorLayoutField[];
};

export type EntryEditorLayoutModel = {
  mainSections: EntryEditorLayoutSection[];
  railSections: EntryEditorLayoutSection[];
  advancedSections: EntryEditorLayoutSection[];
  hasConfiguredLayout: boolean;
};

const PRIMARY_FIELD_NAMES = new Set([
  "title",
  "name",
  "headline",
  "subtitle",
  "summary",
  "excerpt",
  "description",
  "body",
  "content",
  "article",
  "lesson",
]);

const RAIL_FIELD_NAMES = new Set([
  "slug",
  "author",
  "authors",
  "template",
  "visibility",
  "status",
  "scheduled_at",
  "published_at",
  "featured_image",
  "hero_image",
]);

const ADVANCED_FIELD_NAMES = new Set([
  "legacy_id",
  "external_id",
  "integration_id",
  "raw_config",
  "metadata",
  "meta",
  "canonical_url",
  "canonical_override",
]);

function normalizeFieldName(name: string): string {
  return name.trim().toLowerCase();
}

function humanizeFieldName(name: string): string {
  return name
    .replace(/[_-]+/g, " ")
    .replace(/\s+/g, " ")
    .trim()
    .replace(/\b\w/g, (char) => char.toUpperCase());
}

function fieldByName(fields: CollectionField[]): Map<string, CollectionField> {
  return new Map(fields.map((field) => [field.name, field]));
}

function fieldRefName(ref: { name?: string } | string): string {
  return typeof ref === "string" ? ref : ref.name ?? "";
}

function fieldRefWidth(ref: { width?: string } | string, field: CollectionField): EntryEditorFieldWidth {
  if (typeof ref !== "string" && ref.width === "half") return "half";
  if (typeof ref !== "string" && ref.width === "full") return "full";
  return defaultFieldWidth(field);
}

export function defaultFieldWidth(field: CollectionField): EntryEditorFieldWidth {
  const customKind = String(field.config?.input_kind ?? field.config?.kind ?? "");
  if (
    field.type === "document" ||
    field.type === "json" ||
    field.type === "textarea" ||
    customKind === "code" ||
    customKind === "textarea" ||
    field.cardinality === "one_to_many" ||
    field.cardinality === "many_to_many"
  ) {
    return "full";
  }
  return "half";
}

function defaultFieldZone(field: CollectionField, hasPrimaryDocumentField: boolean): EntryEditorFieldZone {
  const name = normalizeFieldName(field.name);

  if (ADVANCED_FIELD_NAMES.has(name) || name.startsWith("raw_") || name.endsWith("_id")) {
    return "advanced";
  }

  if (
    RAIL_FIELD_NAMES.has(name) ||
    name.startsWith("seo_") ||
    name.startsWith("canonical_") ||
    (name === "featured_image" && hasPrimaryDocumentField)
  ) {
    return "rail";
  }

  if (PRIMARY_FIELD_NAMES.has(name) || field.type === "document") {
    return "main";
  }

  return "main";
}

function sectionLabelForZone(zone: EntryEditorFieldZone): string {
  switch (zone) {
    case "rail":
      return "Details";
    case "advanced":
      return "Advanced";
    default:
      return "Content";
  }
}

function sectionId(label: string, index: number, zone: EntryEditorFieldZone): string {
  const slug = label
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "");
  return `${zone}-${slug || "section"}-${index}`;
}

function pushDefaultSection(
  sections: EntryEditorLayoutSection[],
  zone: EntryEditorFieldZone,
  fields: EntryEditorLayoutField[],
) {
  if (fields.length === 0) return;
  sections.push({
    id: sectionId(sectionLabelForZone(zone), sections.length, zone),
    label: sectionLabelForZone(zone),
    zone,
    fields,
  });
}

export function buildEntryEditorLayoutModel(params: {
  fields: CollectionField[];
  layout?: CollectionEditorLayout | null;
}): EntryEditorLayoutModel {
  const fields = params.fields;
  const byName = fieldByName(fields);
  const assigned = new Set<string>();
  const configuredSections = params.layout?.sections ?? [];
  const mainSections: EntryEditorLayoutSection[] = [];
  const railSections: EntryEditorLayoutSection[] = [];
  const advancedSections: EntryEditorLayoutSection[] = [];

  configuredSections.forEach((section, index) => {
    const zone: EntryEditorFieldZone = section.zone === "rail" || section.zone === "advanced" ? section.zone : "main";
    const sectionFields = (section.fields ?? [])
      .map((ref) => {
        const name = fieldRefName(ref);
        const field = byName.get(name);
        if (!field) return null;
        assigned.add(field.name);
        return {
          field,
          width: zone === "main" ? fieldRefWidth(ref, field) : "full",
        } satisfies EntryEditorLayoutField;
      })
      .filter((item): item is EntryEditorLayoutField => Boolean(item));

    if (sectionFields.length === 0) return;

    const nextSection: EntryEditorLayoutSection = {
      id: sectionId(section.label || sectionLabelForZone(zone), index, zone),
      label: section.label || sectionLabelForZone(zone),
      zone,
      fields: sectionFields,
    };

    if (zone === "rail") {
      railSections.push(nextSection);
    } else if (zone === "advanced") {
      advancedSections.push(nextSection);
    } else {
      mainSections.push(nextSection);
    }
  });

  const unassigned = fields.filter((field) => !assigned.has(field.name));
  const hasPrimaryDocumentField = fields.some((field) =>
    field.type === "document" && ["body", "content", "article", "lesson", "description"].includes(normalizeFieldName(field.name)),
  );

  const defaultMain: EntryEditorLayoutField[] = [];
  const defaultRail: EntryEditorLayoutField[] = [];
  const defaultAdvanced: EntryEditorLayoutField[] = [];

  for (const field of unassigned) {
    const zone = defaultFieldZone(field, hasPrimaryDocumentField);
    const layoutField: EntryEditorLayoutField = {
      field,
      width: zone === "main" ? defaultFieldWidth(field) : "full",
    };
    if (zone === "rail") {
      defaultRail.push(layoutField);
    } else if (zone === "advanced") {
      defaultAdvanced.push(layoutField);
    } else {
      defaultMain.push(layoutField);
    }
  }

  pushDefaultSection(mainSections, "main", defaultMain);
  pushDefaultSection(railSections, "rail", defaultRail);
  pushDefaultSection(advancedSections, "advanced", defaultAdvanced);

  if (mainSections.length === 0 && (railSections.length > 0 || advancedSections.length > 0)) {
    const fallbackFields = [...railSections, ...advancedSections].flatMap((section) => section.fields);
    mainSections.push({
      id: "main-content-fallback",
      label: "Content",
      zone: "main",
      fields: fallbackFields.map((item) => ({ ...item, width: defaultFieldWidth(item.field) })),
    });
    railSections.length = 0;
    advancedSections.length = 0;
  }

  return {
    mainSections,
    railSections,
    advancedSections,
    hasConfiguredLayout: configuredSections.length > 0,
  };
}

export function fieldDisplayLabel(field: CollectionField): string {
  return field.label || humanizeFieldName(field.name) || field.name;
}
