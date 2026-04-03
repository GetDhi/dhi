type Theme = "light" | "dark";

const STORAGE_KEY = "dhi:theme";

function getInitial(): Theme {
  const stored = localStorage.getItem(STORAGE_KEY);
  if (stored === "light" || stored === "dark") return stored;
  return window.matchMedia("(prefers-color-scheme: dark)").matches
    ? "dark"
    : "light";
}

let current: Theme = $state(getInitial());

function apply(value: Theme) {
  document.documentElement.classList.toggle("dark", value === "dark");
  localStorage.setItem(STORAGE_KEY, value);
}

// Apply initial theme immediately (intentionally captures initial value)
apply(getInitial());

export const theme = {
  get current() {
    return current;
  },
  get isDark() {
    return current === "dark";
  },
  toggle() {
    current = current === "light" ? "dark" : "light";
    apply(current);
  },
  set(value: Theme) {
    current = value;
    apply(current);
  },
};
