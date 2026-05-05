import type { CollectionField } from "$lib/api/spaces";
import type { CollectionScope, FieldAccessLevel } from "$lib/api/permissions";
import { normalizeDocumentValue } from "$lib/editor/document-schema";

export type LocaleOption = {
  code: string;
  label: string;
  direction?: "ltr" | "rtl";
};

export function roleMatches(allowedRoles: string[] | undefined, currentRoleName: string): boolean {
  if (!allowedRoles || allowedRoles.length === 0) return true;
  if (!currentRoleName) return true;
  return allowedRoles.some((role) => role.trim().toLowerCase() === currentRoleName);
}

export function isSystemRole(role: string): boolean {
  return ["owner", "admin", "editor", "author", "viewer"].includes(role);
}

export function scopedFieldAccess(
  fieldName: string,
  currentCollectionScope: CollectionScope | null,
): FieldAccessLevel {
  const scoped = currentCollectionScope?.field_access?.[fieldName];
  if (scoped === "hidden" || scoped === "read" || scoped === "write") {
    return scoped;
  }
  return "write";
}

export function fieldAccessLevel(
  field: CollectionField,
  currentRoleName: string,
  currentCollectionScope: CollectionScope | null,
): FieldAccessLevel {
  const scopeLevel = scopedFieldAccess(field.name, currentCollectionScope);
  if (scopeLevel === "hidden") {
    return "hidden";
  }
  if (!roleMatches(field.read_roles, currentRoleName)) {
    return "hidden";
  }
  if (scopeLevel === "read") {
    return "read";
  }
  if (!roleMatches(field.write_roles, currentRoleName)) {
    return "read";
  }
  return "write";
}

export function fieldReadOnly(
  field: CollectionField,
  currentRoleName: string,
  currentCollectionScope: CollectionScope | null,
): boolean {
  return fieldAccessLevel(field, currentRoleName, currentCollectionScope) !== "write";
}

export function fieldAccessLabel(
  field: CollectionField,
  currentRoleName: string,
  currentCollectionScope: CollectionScope | null,
): string | null {
  return fieldAccessLevel(field, currentRoleName, currentCollectionScope) === "read" ? "Read only" : null;
}

export function fieldAccessVariant(
  field: CollectionField,
  currentRoleName: string,
  currentCollectionScope: CollectionScope | null,
): "outline" | "secondary" {
  return fieldAccessLevel(field, currentRoleName, currentCollectionScope) === "read" ? "outline" : "secondary";
}

export function writableEntryData(
  data: Record<string, unknown>,
  writableFields: CollectionField[],
): Record<string, unknown> {
  const next: Record<string, unknown> = {};
  for (const field of writableFields) {
    if (field.name in data) {
      next[field.name] = field.type === "document"
        ? normalizeDocumentValue(data[field.name])
        : data[field.name];
    }
  }
  return next;
}

export function fieldJsonValue(
  fieldName: string,
  formData: Record<string, unknown>,
): string {
  const value = formData[fieldName];
  if (typeof value === "string") {
    return value;
  }
  return JSON.stringify(value ?? null, null, 2);
}

export function getLocaleLabel(code: string, availableLocales: LocaleOption[]): string {
  return availableLocales.find((locale) => locale.code === code)?.label ?? code;
}

export function localeDirection(
  code: string,
  availableLocales: LocaleOption[],
  rtlLocales: Set<string>,
): "ltr" | "rtl" {
  return availableLocales.find((locale) => locale.code === code)?.direction ?? (rtlLocales.has(code) ? "rtl" : "ltr");
}

export function fieldInputDirection(
  field: CollectionField,
  localizationActive: boolean,
  currentLocale: string,
  defaultLocale: string,
  availableLocales: LocaleOption[],
  rtlLocales: Set<string>,
): "ltr" | "rtl" {
  if (field.localized && localizationActive) {
    return localeDirection(currentLocale || defaultLocale, availableLocales, rtlLocales);
  }
  return "ltr";
}

export function fieldScopeLabel(field: CollectionField, collectionLocalized: boolean): string {
  if (!collectionLocalized) return "Shared";
  return field.localized ? "Localized" : "Shared";
}

export function fieldScopeVariant(
  field: CollectionField,
  collectionLocalized: boolean,
): "default" | "secondary" | "outline" {
  if (!collectionLocalized) return "outline";
  return field.localized ? "default" : "secondary";
}

export function fieldDefinition(
  fieldName: string,
  visibleFields: CollectionField[],
): CollectionField | null {
  return visibleFields.find((field) => field.name === fieldName) ?? null;
}

export function relationAllowsMultiple(field: CollectionField): boolean {
  return field.cardinality === "one_to_many" || field.cardinality === "many_to_many";
}

export function relationValues(
  fieldName: string,
  formData: Record<string, unknown>,
): string[] {
  const value = formData[fieldName];
  if (Array.isArray(value)) {
    return value.map(String).filter(Boolean);
  }
  if (typeof value === "string" && value.trim() !== "") {
    return [value];
  }
  return [];
}
