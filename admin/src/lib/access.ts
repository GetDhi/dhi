import type { Capabilities } from "$lib/api/permissions";
import type { Collection } from "$lib/api/spaces";

export function canAccessPath(
  capabilities: Capabilities | undefined,
  path: string,
): boolean {
  if (!capabilities) return true;

  if (
    path === "/" ||
    path === "/profile" ||
    path === "/analytics" ||
    path === "/forms" ||
    path === "/collaboration" ||
    path === "/extensions" ||
    path === "/dev-tools"
  ) {
    return capabilities.read_admin;
  }

  if (path === "/spaces/new") {
    return capabilities.read_admin;
  }

  if (path === "/media") {
    return capabilities.read_admin;
  }

  if (path === "/comments") {
    return capabilities.moderate_comments || capabilities.read_admin;
  }

  if (path === "/subscribers") {
    return capabilities.manage_subscribers;
  }

  if (path === "/newsletter") {
    return capabilities.send_newsletters || capabilities.manage_subscribers;
  }

  if (path === "/members") {
    return (
      capabilities.manage_members ||
      capabilities.manage_roles ||
      capabilities.manage_api_keys
    );
  }

  if (path === "/members/roles") {
    return capabilities.manage_roles;
  }

  if (path === "/members/api-keys") {
    return capabilities.manage_api_keys;
  }

  if (path === "/automation") {
    return capabilities.manage_automation || capabilities.view_audit_logs;
  }

  if (path === "/automation/webhooks" || path === "/automation/flows") {
    return capabilities.manage_automation;
  }

  if (path === "/automation/audit-log") {
    return capabilities.view_audit_logs;
  }

  if (path === "/settings") {
    return (
      capabilities.manage_site ||
      capabilities.manage_domains ||
      capabilities.manage_collections
    );
  }

  if (path === "/settings/localization") {
    return capabilities.manage_site;
  }

  if (path === "/settings/security") {
    return capabilities.manage_site;
  }

  if (path === "/settings/organization") {
    return capabilities.manage_site;
  }

  if (
    path === "/settings/collections" ||
    path.startsWith("/settings/collections/")
  ) {
    return capabilities.manage_collections;
  }

  if (path === "/export") {
    return capabilities.export_data;
  }

  return true;
}

export function canAccessCollectionPath(
  capabilities: Capabilities | undefined,
  collections: Collection[],
  collectionName: string,
  isCreateRoute: boolean,
): boolean {
  if (!collectionName) return false;
  const exists = collections.some((collection) => collection.name === collectionName);
  if (!exists) return false;
  if (!capabilities) return true;
  if (isCreateRoute) {
    return capabilities.manage_entries;
  }
  return capabilities.read_admin;
}
