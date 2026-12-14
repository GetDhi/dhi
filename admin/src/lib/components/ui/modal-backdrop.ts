// The primitive defers touch dismissal from pointerdown to click. Handle an
// explicit backdrop click directly so quick taps cannot miss that listener.
// Child menus/selects retain their own outside-interaction behavior.
export function createModalBackdrop(options: {
  close: () => void;
  behavior: () => string;
  onInteractOutside: (event: PointerEvent) => void;
}) {
  let ownsPointer = false;
  return {
    onpointerdown(event: PointerEvent) {
      const popup = [...document.querySelectorAll(
        '[data-slot="dropdown-menu-content"], [data-slot="select-content"], [data-slot="popover-content"]',
      )].some(el => el.getAttribute("data-state") !== "closed" && !el.hasAttribute("data-closed") && el.getClientRects().length > 0);
      ownsPointer = event.target === event.currentTarget && !popup;
      if (ownsPointer) event.stopPropagation();
    },
    onclick(event: MouseEvent) {
      if (!ownsPointer || event.target !== event.currentTarget) return;
      ownsPointer = false;
      if (!["close", "defer-otherwise-close"].includes(options.behavior())) return;
      const outside = event instanceof PointerEvent ? event : new PointerEvent("click", {
        cancelable: true, clientX: event.clientX, clientY: event.clientY,
      });
      options.onInteractOutside(outside);
      if (!outside.defaultPrevented) options.close();
    },
  };
}
