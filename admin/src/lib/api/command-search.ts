import { api } from "./client";
import type { SearchResult } from "./content";

export interface CommandSearchCollection {
  name: string;
  label: string;
}

export interface CommandSearchAsset {
  id: string;
  name: string;
  description: string;
}

export interface CommandSearchMember {
  user_id: string;
  name: string;
  email: string;
  role: string;
  description: string;
}

export interface CommandSearchRole {
  name: string;
  label: string;
  description: string;
}

export interface CommandSearchApiKey {
  id: string;
  name: string;
  role: string;
  description: string;
}

export interface CommandSearchWebhook {
  id: string;
  name: string;
  description: string;
}

export interface CommandSearchFlow {
  id: string;
  name: string;
  description: string;
}

export interface CommandSearchResponse {
  entries: SearchResult[];
  collections: CommandSearchCollection[];
  assets: CommandSearchAsset[];
  members: CommandSearchMember[];
  roles: CommandSearchRole[];
  api_keys: CommandSearchApiKey[];
  webhooks: CommandSearchWebhook[];
  flows: CommandSearchFlow[];
}

export const commandSearchApi = {
  search: (space: string, query: string) =>
    api.get<CommandSearchResponse>(
      `/spaces/${space}/command-search?q=${encodeURIComponent(query)}`,
    ),
};
