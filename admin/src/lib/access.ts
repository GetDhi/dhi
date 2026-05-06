import type { Capabilities, CollectionScope } from "$lib/api/permissions";
import type { Collection } from "$lib/api/spaces";

type CollectionAction = "create" | "read" | "update" | "delete";

function scopedCollectionAction(
  scopes: CollectionScope[] | undefined,
  collectionName: string,
  action: CollectionAction,
): boolean | null {
  if (!scopes || scopes.length === 0 || !collectionName) return null;
  const scope = scopes.find((item) => item.collection === collectionName);
  if (!scope) return null;
  return scope.permissions[action];
}

export function canCreateCollectionEntries(
  capabilities: Capabilities | undefined,
  collectionName: string,
  scopes?: CollectionScope[],
): boolean {
  const scoped = scopedCollectionAction(scopes, collectionName, "create");
  if (scoped !== null) return scoped;
  if (!capabilities) return true;
  return capabilities.manage_entries;
}

export function canUpdateCollectionEntries(
  capabilities: Capabilities | undefined,
  collectionName: string,
  scopes?: CollectionScope[],
): boolean {
  const scoped = scopedCollectionAction(scopes, collectionName, "update");
  if (scoped !== null) return scoped;
  if (!capabilities) return true;
  return capabilities.manage_entries;
}

export function canDeleteCollectionEntries(
  capabilities: Capabilities | undefined,
  collectionName: string,
  scopes?: CollectionScope[],
): boolean {
  const scoped = scopedCollectionAction(scopes, collectionName, "delete");
  if (scoped !== null) return scoped;
  if (!capabilities) return true;
  return capabilities.manage_entries;
}

export function canReadCollectionEntries(
  capabilities: Capabilities | undefined,
  collectionName: string,
  scopes?: CollectionScope[],
): boolean {
  const scoped = scopedCollectionAction(scopes, collectionName, "read");
  if (scoped !== null) return scoped;
  if (!capabilities) return true;
  return capabilities.read_admin;
}

export function canAccessPath(
  capabilities: Capabilities | undefined,
  path: string,
): boolean {
  if (!capabilities) return true;

  if (
    path === "/" ||
    path === "/profile" ||
    path === "/analytics" ||
    path === "/launch-readiness" ||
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
  scopes?: CollectionScope[],
): boolean {
  if (!collectionName) return false;
  const collection = collections.find((item) => item.name === collectionName);
  if (!collection) return false;
  if (isCreateRoute) {
    if (canCreateCollectionEntries(capabilities, collectionName, scopes)) return true;
    return Boolean(
      capabilities?.create_proposals &&
        canReadCollectionEntries(capabilities, collectionName, scopes),
    );
  }
  return canReadCollectionEntries(capabilities, collectionName, scopes);
}
