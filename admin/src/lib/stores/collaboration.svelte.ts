import { auth } from "$lib/stores/auth.svelte";
import { app } from "$lib/stores/app.svelte";
import type {
  ActivityItem,
  DocumentSession,
  DocumentSessionStateNotice,
  EntryLease,
  PresenceUser,
  RealtimeEvent,
} from "$lib/api/collaboration";

interface PresenceLocation {
  path: string;
  label: string;
  collection?: string;
  entryId?: string;
  fieldName?: string;
  locale?: string;
  documentSession?: string;
  workspace?: string;
  activityKind?: string;
  threadId?: string;
  status?: "online" | "idle" | "editing";
}

interface State {
  connected: boolean;
  socket: WebSocket | null;
  spaceSlug: string;
  users: PresenceUser[];
  documentSessions: DocumentSession[];
  leases: EntryLease[];
  activity: ActivityItem[];
  documentStateNotices: Record<string, DocumentSessionStateNotice>;
  location: PresenceLocation;
  reconnectTimer: ReturnType<typeof setTimeout> | null;
}

const state: State = $state({
  connected: false,
  socket: null,
  spaceSlug: "",
  users: [],
  documentSessions: [],
  leases: [],
  activity: [],
  documentStateNotices: {},
  location: {
    path: "/",
    label: "Dashboard",
    status: "online",
  },
  reconnectTimer: null,
});

function buildSocketURL(spaceSlug: string, location: PresenceLocation): string {
  const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  const url = new URL(`${protocol}//${window.location.host}/api/v1/spaces/${spaceSlug}/realtime`);
  url.searchParams.set("path", location.path);
  url.searchParams.set("label", location.label);
  if (location.collection) url.searchParams.set("collection", location.collection);
  if (location.entryId) url.searchParams.set("entry_id", location.entryId);
  if (location.fieldName) url.searchParams.set("field_name", location.fieldName);
  if (location.locale) url.searchParams.set("locale", location.locale);
  if (location.documentSession) url.searchParams.set("document_session", location.documentSession);
  if (location.workspace) url.searchParams.set("workspace", location.workspace);
  if (location.activityKind) url.searchParams.set("activity_kind", location.activityKind);
  if (location.threadId) url.searchParams.set("thread_id", location.threadId);
  if (location.status) url.searchParams.set("status", location.status);
  return url.toString();
}

function mergeLease(incoming: EntryLease) {
  const index = state.leases.findIndex((item) => item.entry_id === incoming.entry_id);
  if (index === -1) {
    state.leases = [incoming, ...state.leases];
    return;
  }
  state.leases[index] = incoming;
  state.leases = [...state.leases];
}

function removeLease(lease: EntryLease) {
  state.leases = state.leases.filter((item) => item.entry_id !== lease.entry_id);
}

function prependActivity(item: ActivityItem) {
  state.activity = [item, ...state.activity.filter((existing) => existing.id !== item.id)].slice(0, 50);
}

function dedupeUsers(users: PresenceUser[]): PresenceUser[] {
  const items = new Map<string, PresenceUser>();
  for (const user of users) {
    const existing = items.get(user.id);
    if (!existing || new Date(user.last_seen).getTime() > new Date(existing.last_seen).getTime()) {
      items.set(user.id, user);
    }
  }
  return [...items.values()].sort((left, right) => new Date(right.last_seen).getTime() - new Date(left.last_seen).getTime());
}

function sendPresence() {
  if (!state.socket || state.socket.readyState !== WebSocket.OPEN) return;
  state.socket.send(JSON.stringify({
    type: "presence.update",
    status: state.location.status ?? "online",
    location: state.location.path,
    location_label: state.location.label,
    collection: state.location.collection ?? "",
    entry_id: state.location.entryId ?? "",
    field_name: state.location.fieldName ?? "",
    locale: state.location.locale ?? "",
    document_session: state.location.documentSession ?? "",
    workspace: state.location.workspace ?? "",
    activity_kind: state.location.activityKind ?? "",
    thread_id: state.location.threadId ?? "",
  }));
}

function connect(spaceSlug: string) {
  if (!auth.isAuthenticated || !spaceSlug) return;
  if (state.socket && state.spaceSlug === spaceSlug && state.socket.readyState <= WebSocket.OPEN) return;
  collaboration.disconnect(false);
  state.spaceSlug = spaceSlug;
  const targetSpaceSlug = spaceSlug;
  const socket = new WebSocket(buildSocketURL(targetSpaceSlug, state.location));
  state.socket = socket;

  socket.onopen = () => {
    state.connected = true;
    sendPresence();
  };
  socket.onmessage = (event) => {
    const message = JSON.parse(event.data) as RealtimeEvent;
    switch (message.type) {
      case "snapshot": {
        const payload = message.payload ?? {};
        state.users = (payload.users as PresenceUser[] | undefined) ?? [];
        state.documentSessions = (payload.document_sessions as DocumentSession[] | undefined) ?? [];
        state.leases = (payload.leases as EntryLease[] | undefined) ?? [];
        state.activity = (payload.activity as ActivityItem[] | undefined) ?? [];
        break;
      }
      case "presence.updated":
        state.users = ((message.payload?.users as PresenceUser[]) ?? []).slice();
        state.documentSessions = ((message.payload?.document_sessions as DocumentSession[]) ?? []).slice();
        break;
      case "activity.created":
        if (message.payload?.item) {
          prependActivity(message.payload.item as ActivityItem);
        }
        break;
      case "document.session.updated":
        if (message.payload?.state) {
          const stateNotice = message.payload.state as DocumentSessionStateNotice;
          state.documentStateNotices = {
            ...state.documentStateNotices,
            [stateNotice.key]: stateNotice,
          };
        }
        break;
      case "entry.lease_acquired":
      case "entry.lease_renewed":
      case "entry.lease_taken_over":
        if (message.payload?.lease) {
          mergeLease(message.payload.lease as EntryLease);
        }
        break;
      case "entry.lease_released":
        if (message.payload?.lease) {
          removeLease(message.payload.lease as EntryLease);
        }
        break;
    }
  };
  socket.onclose = () => {
    if (state.socket !== socket) return;
    state.connected = false;
    state.socket = null;
    if (auth.isAuthenticated && app.currentSpace?.slug === targetSpaceSlug && state.spaceSlug === targetSpaceSlug) {
      state.reconnectTimer = setTimeout(() => connect(targetSpaceSlug), 1500);
    }
  };
  socket.onerror = () => {
    state.connected = false;
  };
}

export const collaboration = {
  get connected() {
    return state.connected;
  },
  get users() {
    return state.users;
  },
  get documentSessions() {
    return state.documentSessions;
  },
  get leases() {
    return state.leases;
  },
  get activity() {
    return state.activity;
  },

  ensureConnected(spaceSlug: string) {
    if (!spaceSlug) return;
    connect(spaceSlug);
  },

  disconnect(clear = true) {
    if (state.reconnectTimer) {
      clearTimeout(state.reconnectTimer);
      state.reconnectTimer = null;
    }
    if (state.socket) {
      state.socket.close();
      state.socket = null;
    }
    state.connected = false;
    if (clear) {
      state.spaceSlug = "";
      state.users = [];
      state.documentSessions = [];
      state.leases = [];
      state.activity = [];
      state.documentStateNotices = {};
    }
  },

  hydrate(users: PresenceUser[], documentSessions: DocumentSession[], leases: EntryLease[], activity: ActivityItem[]) {
    state.users = users.slice();
    state.documentSessions = documentSessions.slice();
    state.leases = leases.slice();
    state.activity = activity.slice();
    state.documentStateNotices = {};
  },

  latestDocumentStateNotice(key: string) {
    return state.documentStateNotices[key] ?? null;
  },

  sessionsForCollection(collection: string) {
    return state.documentSessions.filter((session) => session.collection === collection);
  },

  sessionsForEntry(collection: string, entryId: string) {
    return state.documentSessions.filter((session) => session.collection === collection && session.entry_id === entryId);
  },

  sessionsForField(collection: string, entryId: string, fieldName: string, locale?: string) {
    return state.documentSessions.filter((session) =>
      session.collection === collection &&
      session.entry_id === entryId &&
      session.field_name === fieldName &&
      ((session.locale ?? "") === (locale ?? "")),
    );
  },

  sessionsForThread(collection: string, entryId: string, threadId: string) {
    return state.documentSessions.filter((session) =>
      session.collection === collection &&
      session.entry_id === entryId &&
      session.users.some((user) => user.thread_id === threadId),
    );
  },

  usersForEntry(collection: string, entryId: string, excludeUserId?: string) {
    const sessionUsers = state.documentSessions
      .filter((session) => session.collection === collection && session.entry_id === entryId)
      .flatMap((session) => session.users);
    const otherUsers = state.users.filter((user) =>
      user.collection === collection &&
      user.entry_id === entryId &&
      !user.document_session?.trim(),
    );
    return dedupeUsers([...sessionUsers, ...otherUsers]).filter((user) => user.id !== excludeUserId);
  },

  findSession(key: string) {
    return state.documentSessions.find((session) => session.key === key) ?? null;
  },

  setLocation(location: PresenceLocation) {
    state.location = {
      ...state.location,
      ...location,
    };
    sendPresence();
  },
};
