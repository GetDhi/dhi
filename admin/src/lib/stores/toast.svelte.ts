interface Toast {
  id: string;
  message: string;
  type: "success" | "error" | "info";
  duration: number;
}

let toasts: Toast[] = $state([]);
let counter = 0;

function addToast(message: string, type: Toast["type"], duration = 4000) {
  const id = String(++counter);
  toasts.push({ id, message, type, duration });
  if (duration > 0) {
    setTimeout(() => dismiss(id), duration);
  }
}

function dismiss(id: string) {
  toasts = toasts.filter((t) => t.id !== id);
}

export const toast = {
  get all() {
    return toasts;
  },
  success: (message: string) => addToast(message, "success"),
  error: (message: string) => addToast(message, "error", 0),
  info: (message: string) => addToast(message, "info"),
  dismiss,
  dismissSuccess: () => {
    toasts = toasts.filter((notification) => notification.type !== "success");
  },
  clear: () => {
    toasts = [];
  },
};
