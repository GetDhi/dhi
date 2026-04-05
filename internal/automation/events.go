package automation

import "strings"

type EventDefinition struct {
	Name        string `json:"name"`
	Category    string `json:"category"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

var supportedEvents = []EventDefinition{
	{Name: "entry.created", Category: "content", Label: "Entry created", Description: "A new entry is created in a collection."},
	{Name: "entry.updated", Category: "content", Label: "Entry updated", Description: "An existing entry is updated."},
	{Name: "entry.deleted", Category: "content", Label: "Entry deleted", Description: "An entry is deleted."},
	{Name: "entry.published", Category: "content", Label: "Entry published", Description: "An entry becomes publicly live."},
	{Name: "entry.unpublished", Category: "content", Label: "Entry unpublished", Description: "A previously published entry is taken off the live site."},
	{Name: "entry.scheduled", Category: "content", Label: "Entry scheduled", Description: "An entry is scheduled for future publishing."},
	{Name: "entry.version_restored", Category: "content", Label: "Entry version restored", Description: "An older entry version is restored."},
	{Name: "entry.translation_created", Category: "content", Label: "Entry translation created", Description: "A translated entry variant is created."},
	{Name: "comment.created", Category: "communications", Label: "Comment created", Description: "A visitor submits a new comment."},
	{Name: "comment.approved", Category: "communications", Label: "Comment approved", Description: "A comment is approved in moderation."},
	{Name: "comment.rejected", Category: "communications", Label: "Comment rejected", Description: "A comment is rejected in moderation."},
	{Name: "subscriber.added", Category: "communications", Label: "Subscriber added", Description: "A newsletter subscriber is added or signs up."},
	{Name: "subscriber.unsubscribed", Category: "communications", Label: "Subscriber unsubscribed", Description: "A newsletter subscriber unsubscribes."},
	{Name: "newsletter.scheduled", Category: "communications", Label: "Newsletter scheduled", Description: "A newsletter issue is scheduled for later delivery."},
	{Name: "newsletter.sent", Category: "communications", Label: "Newsletter sent", Description: "A newsletter issue has been dispatched."},
	{Name: "asset.created", Category: "media", Label: "Asset uploaded", Description: "A new asset is uploaded to the media library."},
	{Name: "asset.updated", Category: "media", Label: "Asset updated", Description: "An asset's metadata is updated."},
	{Name: "asset.deleted", Category: "media", Label: "Asset deleted", Description: "An asset is deleted from the media library."},
	{Name: "site.updated", Category: "site", Label: "Site settings updated", Description: "Site settings are updated."},
	{Name: "collection.created", Category: "structure", Label: "Collection created", Description: "A collection is created."},
	{Name: "collection.updated", Category: "structure", Label: "Collection updated", Description: "A collection schema or settings are updated."},
	{Name: "collection.deleted", Category: "structure", Label: "Collection deleted", Description: "A collection is deleted."},
	{Name: "domain.created", Category: "site", Label: "Domain created", Description: "A custom domain is added to a space."},
	{Name: "role.created", Category: "access", Label: "Role created", Description: "A custom role is created."},
	{Name: "role.updated", Category: "access", Label: "Role updated", Description: "A role's core capabilities or metadata are updated."},
	{Name: "role.deleted", Category: "access", Label: "Role deleted", Description: "A custom role is deleted."},
	{Name: "role.scopes_updated", Category: "access", Label: "Role scopes updated", Description: "Collection or field scopes are updated for a role."},
	{Name: "member.added", Category: "access", Label: "Member added", Description: "A member is added to a space."},
	{Name: "member.role_updated", Category: "access", Label: "Member role updated", Description: "A member's assigned role changes."},
	{Name: "member.removed", Category: "access", Label: "Member removed", Description: "A member is removed from a space."},
	{Name: "api_key.created", Category: "access", Label: "API key created", Description: "A new API key is created."},
	{Name: "api_key.revoked", Category: "access", Label: "API key revoked", Description: "An API key is revoked."},
	{Name: "webhook.test", Category: "automation", Label: "Webhook tested", Description: "A manual webhook test payload is sent."},
	{Name: "flow.created", Category: "automation", Label: "Flow created", Description: "A new automation flow is created."},
}

func EventCatalog() []EventDefinition {
	catalog := make([]EventDefinition, len(supportedEvents))
	copy(catalog, supportedEvents)
	return catalog
}

func IsSupportedEvent(name string) bool {
	name = strings.TrimSpace(strings.ToLower(name))
	for _, event := range supportedEvents {
		if event.Name == name {
			return true
		}
	}
	return false
}

func NormalizeEventNames(events []string) []string {
	normalized := make([]string, 0, len(events))
	seen := make(map[string]struct{}, len(events))
	for _, event := range events {
		name := strings.TrimSpace(strings.ToLower(event))
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		normalized = append(normalized, name)
	}
	return normalized
}

func EventPayload(resourceType, resourceID string, data map[string]any) map[string]any {
	payload := map[string]any{
		"meta": map[string]any{
			"schema_version": 1,
			"resource_type":  strings.TrimSpace(resourceType),
			"resource_id":    strings.TrimSpace(resourceID),
		},
	}
	for key, value := range data {
		payload[key] = value
	}
	return payload
}
