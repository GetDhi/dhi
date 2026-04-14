import * as Y from "yjs";
import { Awareness, applyAwarenessUpdate, encodeAwarenessUpdate, removeAwarenessStates } from "y-protocols/awareness";

export type DocumentCollabStatus = "connecting" | "active" | "reconnecting" | "degraded" | "disabled";

export interface DocumentCollabUser {
  name: string;
  color: string;
}

export interface DocumentCollabSessionSnapshot {
  sessionKey: string;
  status: DocumentCollabStatus;
  writable: boolean;
  degraded: boolean;
  lastSeq: number;
  reason: string;
}

interface DocumentCollabMessage {
  type: string;
  session_key?: string;
  status?: DocumentCollabStatus | string;
  reason?: string;
  writable?: boolean;
  degraded?: boolean;
  last_seq?: number;
  checkpoint?: {
    session_key: string;
    snapshot: string;
    last_seq: number;
  };
  updates?: Array<{
    seq: number;
    session_key: string;
    client_id: number;
    user_id?: string;
    user_name?: string;
    update: string;
    created_at: string;
  }>;
  awareness?: {
    session_key: string;
    client_id: number;
    update?: string;
    removed?: boolean;
    updated_at: string;
  };
}

export interface DocumentCollabSessionOptions {
  spaceSlug: string;
  collection: string;
  entryId: string;
  fieldName: string;
  locale?: string;
  sessionKey: string;
  user: DocumentCollabUser;
}

function buildSocketURL(options: DocumentCollabSessionOptions): string {
  const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  const url = new URL(
    `${protocol}//${window.location.host}/api/v1/spaces/${options.spaceSlug}/collaboration/document-realtime/${options.collection}/${options.entryId}/${encodeURIComponent(options.fieldName)}`,
  );
  if (options.locale) {
    url.searchParams.set("locale", options.locale);
  }
  return url.toString();
}

function encodeBytes(value: Uint8Array): string {
  let binary = "";
  for (let index = 0; index < value.length; index += 1) {
    binary += String.fromCharCode(value[index]);
  }
  return btoa(binary);
}

function decodeBytes(value: string): Uint8Array {
  const binary = atob(value);
  const bytes = new Uint8Array(binary.length);
  for (let index = 0; index < binary.length; index += 1) {
    bytes[index] = binary.charCodeAt(index);
  }
  return bytes;
}

export class DocumentCollabSession {
  readonly doc = new Y.Doc();
  readonly awareness = new Awareness(this.doc);
  readonly sessionKey: string;

  private readonly options: DocumentCollabSessionOptions;
  private readonly listeners = new Set<(snapshot: DocumentCollabSessionSnapshot) => void>();
  private readonly provider = { awareness: this.awareness };
  private socket: WebSocket | null = null;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private checkpointTimer: ReturnType<typeof setTimeout> | null = null;
  private pendingOutbound: string[] = [];
  private destroyed = false;
  private lastSeq = 0;
  private status: DocumentCollabStatus = "connecting";
  private writable = false;
  private degraded = false;
  private reason = "";
  private reconnectDisabled = false;

  constructor(options: DocumentCollabSessionOptions) {
    this.options = options;
    this.sessionKey = options.sessionKey;
    this.awareness.setLocalStateField("user", options.user);
    this.doc.on("update", this.handleDocUpdate);
    this.awareness.on("update", this.handleAwarenessUpdate);
    this.connect();
  }

  get yProvider() {
    return this.provider;
  }

  subscribe(listener: (snapshot: DocumentCollabSessionSnapshot) => void): () => void {
    this.listeners.add(listener);
    listener(this.snapshot());
    return () => {
      this.listeners.delete(listener);
    };
  }

  destroy() {
    this.destroyed = true;
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    if (this.checkpointTimer) {
      clearTimeout(this.checkpointTimer);
      this.checkpointTimer = null;
    }
    if (this.socket) {
      this.socket.close();
      this.socket = null;
    }
    this.awareness.off("update", this.handleAwarenessUpdate);
    this.doc.off("update", this.handleDocUpdate);
    this.awareness.destroy();
    this.doc.destroy();
    this.listeners.clear();
  }

  private snapshot(): DocumentCollabSessionSnapshot {
    return {
      sessionKey: this.sessionKey,
      status: this.status,
      writable: this.writable,
      degraded: this.degraded,
      lastSeq: this.lastSeq,
      reason: this.reason,
    };
  }

  private emit() {
    const next = this.snapshot();
    this.listeners.forEach((listener) => listener(next));
  }

  private setStatus(status: DocumentCollabStatus, reason = "", degraded = false) {
    this.status = status;
    this.reason = reason;
    this.degraded = degraded;
    this.emit();
  }

  private connect() {
    if (this.destroyed) return;
    if (this.reconnectDisabled) return;
    this.setStatus(this.lastSeq > 0 ? "reconnecting" : "connecting", this.reason, this.degraded);
    const socket = new WebSocket(buildSocketURL(this.options));
    this.socket = socket;

    socket.onopen = () => {
      this.sendMessage({
        type: "join",
        last_seq: this.lastSeq,
        client_id: this.doc.clientID,
      }, false);
      this.flushPendingOutbound();
    };

    socket.onmessage = (event) => {
      const message = JSON.parse(event.data) as DocumentCollabMessage;
      this.handleMessage(message);
    };

    socket.onclose = (event) => {
      if (this.socket !== socket || this.destroyed) return;
      this.socket = null;
      const expiredSession = event.code === 1008 || event.reason.toLowerCase().includes("session expired");
      if (expiredSession || this.status === "disabled") {
        this.reconnectDisabled = true;
        this.setStatus("disabled", this.reason || "Your admin session expired. Reauthenticate to resume live collaboration.", true);
        return;
      }
      this.setStatus("reconnecting", "Realtime collaboration disconnected. Falling back until the session reconnects.", true);
      this.scheduleReconnect();
    };

    socket.onerror = () => {
      if (this.socket !== socket || this.destroyed) return;
      this.setStatus("degraded", "Realtime collaboration is unavailable. Shared draft fallback is still available.", true);
    };
  }

  private scheduleReconnect() {
    if (this.destroyed || this.reconnectTimer) return;
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      this.connect();
    }, 1600);
  }

  private handleMessage(message: DocumentCollabMessage) {
    switch (message.type) {
      case "joined":
        this.writable = Boolean(message.writable);
        this.degraded = Boolean(message.degraded);
        this.reason = message.reason ?? "";
        this.status = (message.status as DocumentCollabStatus) || "active";
        this.lastSeq = Math.max(this.lastSeq, message.last_seq ?? 0);
        this.emit();
        return;
      case "status":
        if ((message.status as DocumentCollabStatus) === "disabled") {
          this.reconnectDisabled = true;
        }
        this.setStatus(
          ((message.status as DocumentCollabStatus) || "degraded"),
          message.reason ?? "Realtime collaboration is unavailable. Shared draft fallback is still available.",
          Boolean(message.degraded ?? true),
        );
        if ((message.status as DocumentCollabStatus) === "disabled" && this.socket) {
          this.socket.close(1008, "session expired");
        }
        return;
      case "checkpoint":
        if (message.checkpoint?.snapshot) {
          Y.applyUpdate(this.doc, decodeBytes(message.checkpoint.snapshot), "remote");
          this.lastSeq = Math.max(this.lastSeq, message.checkpoint.last_seq ?? 0);
          this.emit();
        }
        return;
      case "updates":
        for (const item of message.updates ?? []) {
          if (!item.update) continue;
          Y.applyUpdate(this.doc, decodeBytes(item.update), "remote");
          this.lastSeq = Math.max(this.lastSeq, item.seq ?? 0);
        }
        this.emit();
        return;
      case "awareness":
        if (!message.awareness) return;
        if (message.awareness.removed) {
          removeAwarenessStates(this.awareness, [message.awareness.client_id], "remote");
          return;
        }
        if (message.awareness.update) {
          applyAwarenessUpdate(this.awareness, decodeBytes(message.awareness.update), "remote");
        }
        return;
    }
  }

  private handleDocUpdate = (update: Uint8Array, origin: unknown) => {
    if (this.destroyed || origin === "remote") return;
    this.send({
      type: "update",
      client_id: this.doc.clientID,
      update: encodeBytes(update),
    });
    this.queueCheckpoint();
  };

  private handleAwarenessUpdate = (
    payload: { added: number[]; updated: number[]; removed: number[] },
    origin: unknown,
  ) => {
    if (this.destroyed || origin === "remote") return;
    const changed = [...payload.added, ...payload.updated];
    if (changed.length > 0) {
      this.send({
        type: "awareness",
        client_id: this.doc.clientID,
        update: encodeBytes(encodeAwarenessUpdate(this.awareness, changed)),
      });
    }
  };

  private queueCheckpoint() {
    if (this.checkpointTimer) {
      clearTimeout(this.checkpointTimer);
    }
    this.checkpointTimer = setTimeout(() => {
      this.checkpointTimer = null;
      this.send({
        type: "checkpoint",
        client_id: this.doc.clientID,
        last_seq: this.lastSeq,
        snapshot: encodeBytes(Y.encodeStateAsUpdate(this.doc)),
      });
    }, 1200);
  }

  private send(message: Record<string, unknown>) {
    this.sendMessage(message, true);
  }

  private sendMessage(message: Record<string, unknown>, queueWhenClosed: boolean) {
    const payload = JSON.stringify(message);
    if (!this.socket || this.socket.readyState !== WebSocket.OPEN) {
      if (queueWhenClosed) {
        this.pendingOutbound.push(payload);
      }
      return;
    }
    this.socket.send(payload);
  }

  private flushPendingOutbound() {
    if (!this.socket || this.socket.readyState !== WebSocket.OPEN || this.pendingOutbound.length === 0) {
      return;
    }
    const queued = [...this.pendingOutbound];
    this.pendingOutbound = [];
    for (const payload of queued) {
      this.socket.send(payload);
    }
  }
}
