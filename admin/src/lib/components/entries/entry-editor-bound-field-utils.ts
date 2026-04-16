import type { FieldAccessLevel, CollectionScope } from "$lib/api/permissions";
import type { ExtensionBlockType, ExtensionFieldType, ExtensionSettingField } from "$lib/api/extensions";
import type { CollectionField } from "$lib/api/spaces";
import {
  documentToHtml,
  htmlToLegacyBlocks,
  legacyBlocksToHtml,
} from "$lib/editor/document-schema";
import {
  documentExtensionCompatibilityIssues,
  documentExtensionCompatibilitySummary,
} from "$lib/editor/document-compatibility";
import {
  fieldAccessLabel as labelFieldAccess,
  fieldAccessLevel as readFieldAccessLevel,
  fieldAccessVariant as toneFieldAccess,
  fieldDefinition as findFieldDefinition,
  fieldInputDirection as readFieldInputDirection,
  fieldJsonValue as readFieldJsonValue,
  fieldReadOnly as isFieldReadOnly,
  fieldScopeLabel as labelFieldScope,
  fieldScopeVariant as toneFieldScope,
  getLocaleLabel as labelLocale,
  isSystemRole as readIsSystemRole,
  localeDirection as readLocaleDirection,
  relationAllowsMultiple as doesRelationAllowMultiple,
  relationValues as readRelationValues,
  roleMatches as doesRoleMatch,
  scopedFieldAccess as readScopedFieldAccess,
  writableEntryData as pickWritableEntryData,
} from "$lib/components/entries/entry-editor-field-utils";

type BoundFieldOptions = {
  getFields: () => CollectionField[];
  getVisibleFields: () => CollectionField[];
  getWritableFields: () => CollectionField[];
  getFormData: () => Record<string, unknown>;
  setFormData: (data: Record<string, unknown>) => void;
  getCurrentRoleName: () => string;
  getCurrentCollectionScope: () => CollectionScope | null;
  getExtensionBlockTypes: () => ExtensionBlockType[];
  getExtensionFieldTypes: () => ExtensionFieldType[];
  getLocalizedRichFields: () => CollectionField[];
  getAvailableLocales: () => { code: string; label: string; direction?: "ltr" | "rtl" }[];
  getCurrentLocale: () => string;
  getDefaultLocale: () => string;
  getCollectionLocalized: () => boolean;
  getLocalizationActive: () => boolean;
  getEntryLocale: () => string;
  rtlLocales: Set<string>;
};

export function createEntryEditorBoundFieldUtils(options: BoundFieldOptions) {
  function roleMatches(allowedRoles: string[] | undefined): boolean {
    return doesRoleMatch(allowedRoles, options.getCurrentRoleName());
  }

  function isSystemRole(role: string): boolean {
    return readIsSystemRole(role);
  }

  function scopedFieldAccess(fieldName: string): FieldAccessLevel {
    return readScopedFieldAccess(fieldName, options.getCurrentCollectionScope());
  }

  function fieldAccessLevel(field: CollectionField): FieldAccessLevel {
    return readFieldAccessLevel(field, options.getCurrentRoleName(), options.getCurrentCollectionScope());
  }

  function fieldReadOnly(field: CollectionField): boolean {
    return isFieldReadOnly(field, options.getCurrentRoleName(), options.getCurrentCollectionScope());
  }

  function fieldAccessLabel(field: CollectionField): string | null {
    return labelFieldAccess(field, options.getCurrentRoleName(), options.getCurrentCollectionScope());
  }

  function fieldAccessVariant(field: CollectionField): "outline" | "secondary" {
    return toneFieldAccess(field, options.getCurrentRoleName(), options.getCurrentCollectionScope());
  }

  function writableEntryData(data: Record<string, unknown>): Record<string, unknown> {
    return pickWritableEntryData(data, options.getWritableFields());
  }

  function setField(name: string, value: unknown) {
    const field = options.getFields().find((item) => item.name === name);
    if (field && fieldAccessLevel(field) !== "write") return;
    options.setFormData({
      ...options.getFormData(),
      [name]: value,
    });
  }

  function fieldJsonValue(field: CollectionField): string {
    return readFieldJsonValue(field.name, options.getFormData());
  }

  function documentFieldHtml(field: CollectionField): string {
    return documentToHtml(options.getFormData()[field.name], options.getExtensionBlockTypes(), "read_only");
  }

  function fieldDocumentCompatibilityIssuesForSurface(
    field: CollectionField,
    surface: Parameters<typeof documentExtensionCompatibilityIssues>[2],
  ) {
    return documentExtensionCompatibilityIssues(options.getFormData()[field.name], options.getExtensionBlockTypes(), surface);
  }

  function fieldDocumentCompatibilitySummaryForSurface(
    field: CollectionField,
    surface: Parameters<typeof documentExtensionCompatibilitySummary>[2],
  ): string | null {
    return documentExtensionCompatibilitySummary(options.getFormData()[field.name], options.getExtensionBlockTypes(), surface);
  }

  function fieldDocumentCompatibilityIssues(field: CollectionField) {
    return fieldDocumentCompatibilityIssuesForSurface(field, "editor");
  }

  function fieldDocumentCompatibilitySummary(field: CollectionField): string | null {
    return fieldDocumentCompatibilitySummaryForSurface(field, "editor");
  }

  function fieldDocumentSourceCompatibilitySummary(field: CollectionField): string | null {
    return fieldDocumentCompatibilitySummaryForSurface(field, "source_mode");
  }

  function fieldDocumentSourceCompatibilityIssues(field: CollectionField) {
    return fieldDocumentCompatibilityIssuesForSurface(field, "source_mode");
  }

  function fieldDocumentReadOnlyCompatibilitySummary(field: CollectionField): string | null {
    return fieldDocumentCompatibilitySummaryForSurface(field, "read_only");
  }

  function fieldDocumentReadOnlyCompatibilityIssues(field: CollectionField) {
    return fieldDocumentCompatibilityIssuesForSurface(field, "read_only");
  }

  function localizedDocumentCompatibilitySummaryForData(data: Record<string, unknown>): string | null {
    const localizedRichFields = options.getLocalizedRichFields();
    if (!localizedRichFields.length) return null;
    const parts: string[] = [];
    for (const field of localizedRichFields) {
      const summary = documentExtensionCompatibilitySummary(data[field.name], options.getExtensionBlockTypes(), "localization");
      if (summary) {
        parts.push(`${field.label || field.name}: ${summary}`);
      }
    }
    return parts.length ? parts.join(" • ") : null;
  }

  function extensionFieldDefinition(fieldType: string): ExtensionFieldType | undefined {
    return options.getExtensionFieldTypes().find((item) => item.key === fieldType);
  }

  function customFieldInputKind(field: CollectionField): string | null {
    const definition = extensionFieldDefinition(field.type);
    if (!definition) return null;
    return definition.admin_ui || definition.base_type;
  }

  function customFieldPlaceholder(field: CollectionField): string {
    return extensionFieldDefinition(field.type)?.placeholder || field.label;
  }

  function customFieldNumberLimit(field: CollectionField): number {
    const raw = field.config?.max;
    return typeof raw === "number" && raw > 0 ? raw : 5;
  }

  function customFieldConfigFields(field: CollectionField): ExtensionSettingField[] {
    return extensionFieldDefinition(field.type)?.config_fields ?? [];
  }

  function relationAllowsMultiple(field: CollectionField): boolean {
    return doesRelationAllowMultiple(field);
  }

  function relationValues(field: CollectionField): string[] {
    return readRelationValues(field.name, options.getFormData());
  }

  function blockFieldToHtml(value: unknown): string {
    if (typeof value === "string") return value;
    if (!Array.isArray(value)) return "";
    return legacyBlocksToHtml(value, options.getExtensionBlockTypes());
  }

  function htmlToBlockField(html: string): Array<Record<string, unknown>> {
    return htmlToLegacyBlocks(html, options.getExtensionBlockTypes()) as unknown as Array<Record<string, unknown>>;
  }

  function generateSlug(source: string): string {
    return source
      .toLowerCase()
      .trim()
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-|-$/g, "");
  }

  function getLocaleLabel(code: string): string {
    return labelLocale(code, options.getAvailableLocales());
  }

  function localeDirection(code: string): "ltr" | "rtl" {
    return readLocaleDirection(code, options.getAvailableLocales(), options.rtlLocales);
  }

  function fieldInputDirection(field: CollectionField): "ltr" | "rtl" {
    return readFieldInputDirection(
      field,
      options.getLocalizationActive(),
      options.getCurrentLocale(),
      options.getDefaultLocale(),
      options.getAvailableLocales(),
      options.rtlLocales,
    );
  }

  function fieldScopeLabel(field: CollectionField): string {
    return labelFieldScope(field, options.getCollectionLocalized());
  }

  function fieldScopeVariant(field: CollectionField): "default" | "secondary" | "outline" {
    return toneFieldScope(field, options.getCollectionLocalized());
  }

  function fieldDefinition(fieldName: string): CollectionField | null {
    return findFieldDefinition(fieldName, options.getVisibleFields());
  }

  function documentFieldLocale(field: CollectionField): string {
    if (!field.localized) return "";
    return (options.getCurrentLocale() || options.getEntryLocale() || options.getDefaultLocale()).trim();
  }

  return {
    roleMatches,
    isSystemRole,
    scopedFieldAccess,
    fieldAccessLevel,
    fieldReadOnly,
    fieldAccessLabel,
    fieldAccessVariant,
    writableEntryData,
    setField,
    fieldJsonValue,
    documentFieldHtml,
    fieldDocumentCompatibilityIssues,
    fieldDocumentCompatibilitySummary,
    fieldDocumentSourceCompatibilitySummary,
    fieldDocumentSourceCompatibilityIssues,
    fieldDocumentReadOnlyCompatibilitySummary,
    fieldDocumentReadOnlyCompatibilityIssues,
    localizedDocumentCompatibilitySummaryForData,
    extensionFieldDefinition,
    customFieldInputKind,
    customFieldPlaceholder,
    customFieldNumberLimit,
    customFieldConfigFields,
    relationAllowsMultiple,
    relationValues,
    blockFieldToHtml,
    htmlToBlockField,
    generateSlug,
    getLocaleLabel,
    localeDirection,
    fieldInputDirection,
    fieldScopeLabel,
    fieldScopeVariant,
    fieldDefinition,
    documentFieldLocale,
  };
}
