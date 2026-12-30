# Dialog and sheet scrolling

Dhi uses the local shadcn-Svelte wrappers over Bits UI. Keep Bits UI responsible
for focus trapping, keyboard dismissal, portals, and background scroll locking.
The local changes below are layout only; retain them when updating shadcn.

`Content` is a content-sized flex column bounded by the dynamic viewport.
`Header` and `Footer` do not shrink. `Body` is the scrolling flex item, with
`min-height: 0`, vertical-only scrolling, scroll containment, and a keyboard focus
stop. Its inner stack keeps fields at their natural height instead of compressing them to fit.
The close button stays anchored to `Content`, outside the scrolling body.

```svelte
<Dialog.Content>
  <Dialog.Header>
    <Dialog.Title>Edit item</Dialog.Title>
  </Dialog.Header>
  <form onsubmit={save}>
    <Dialog.Body>
      <!-- Fields, guidance, validation errors -->
    </Dialog.Body>
    <Dialog.Footer>
      <Button type="button" onclick={cancel}>Cancel</Button>
      <Button type="submit">Save</Button>
    </Dialog.Footer>
  </form>
</Dialog.Content>
```

A direct native `form` receives the same flex sizing from `Content`. Buttons stay
inside that form, preserving Enter submission and browser validation. Ordinary
forms need no height or overflow classes. Keep fieldsets and their disabled state
inside the body; disable footer buttons separately during submission.

Use `Sheet.Body` and `AlertDialog.Body` the same way. In confirmations, keep the
title in the header and put the description and review details in the body so a
long warning cannot push the actions out of view. Put sheet actions in
`Sheet.Footer`. Preserve useful accessible names and description associations.

Widths remain caller-owned. Remove old height caps and vertical scroll wrappers
from lists inside a body. Horizontal tables, editable textareas, and code samples
may still need their own scrolling in their own direction. Keep that horizontal
overflow on a local wrapper. Expanded switch/checkbox hit targets can overflow
their layout boxes; the body contains that control overflow instead of
turning the entire form into a horizontal scroller.

There is no separate workspace variant. Existing tabbed role editing and the
appearance preview use the same shell: tabs retain their intentional scrolling
panels; the preview frame fills the remaining space and scrolls its own document.
Explicit working heights on previews and log lists keep those surfaces stable
while loading. Do not add a second scrolling body around an iframe that already
fills its available height.

Verify actual wheel, keyboard, and touch input after changing this contract. See
`admin/tests/modal-scrolling.spec.ts` and `admin/tests/README.md` for browser checks.
