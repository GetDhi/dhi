<script lang="ts">
  import { onMount } from "svelte";
  import { Editor } from "@tiptap/core";
  import StarterKit from "@tiptap/starter-kit";
  import Underline from "@tiptap/extension-underline";
  import Link from "@tiptap/extension-link";
  import Image from "@tiptap/extension-image";
  import Placeholder from "@tiptap/extension-placeholder";
  import TaskList from "@tiptap/extension-task-list";
  import TaskItem from "@tiptap/extension-task-item";
  import { Table } from "@tiptap/extension-table";
  import { TableRow } from "@tiptap/extension-table-row";
  import { TableCell } from "@tiptap/extension-table-cell";
  import { TableHeader } from "@tiptap/extension-table-header";
  import CodeBlockLowlight from "@tiptap/extension-code-block-lowlight";
  import { common, createLowlight } from "lowlight";
  import EditorToolbar from "./EditorToolbar.svelte";
  import SlashMenu from "./SlashMenu.svelte";

  let {
    content = "",
    onchange,
    placeholder = "Start writing, or type / for commands...",
  }: {
    content: string;
    onchange?: (html: string) => void;
    placeholder?: string;
  } = $props();

  let editorElement: HTMLDivElement | undefined = $state();
  let editor: Editor | undefined = $state();
  let wordCount = $state(0);
  let readingTime = $state("0 min");

  // Slash menu state
  let showSlashMenu = $state(false);
  let slashMenuPos = $state({ x: 0, y: 0 });

  const lowlight = createLowlight(common);

  onMount(() => {
    if (!editorElement) return;

    editor = new Editor({
      element: editorElement,
      extensions: [
        StarterKit.configure({
          codeBlock: false, // replaced by CodeBlockLowlight
          heading: { levels: [1, 2, 3, 4, 5, 6] },
        }),
        Underline,
        Link.configure({
          openOnClick: false,
          HTMLAttributes: { class: "text-primary underline" },
        }),
        Image.configure({
          HTMLAttributes: { class: "rounded-lg max-w-full" },
        }),
        Placeholder.configure({ placeholder }),
        TaskList,
        TaskItem.configure({ nested: true }),
        Table.configure({ resizable: true }),
        TableRow,
        TableCell,
        TableHeader,
        CodeBlockLowlight.configure({ lowlight }),
      ],
      content: content || "",
      editorProps: {
        attributes: {
          class:
            "prose prose-neutral dark:prose-invert max-w-none min-h-[200px] px-4 py-3 focus:outline-none",
        },
        handleKeyDown: (_view, event) => {
          if (event.key === "/" && editor && editor.state.selection.empty) {
            const { from } = editor.state.selection;
            const textBefore = editor.state.doc.textBetween(
              Math.max(0, from - 1),
              from,
            );
            // Only show slash menu at start of line or after whitespace
            if (from === 1 || textBefore === "" || /\s/.test(textBefore)) {
              setTimeout(() => {
                const coords = editor!.view.coordsAtPos(from);
                slashMenuPos = { x: coords.left, y: coords.bottom + 4 };
                showSlashMenu = true;
              }, 0);
            }
          }
          return false;
        },
      },
      onUpdate: ({ editor: ed }) => {
        const html = ed.getHTML();
        onchange?.(html);
        updateWordCount(ed);
      },
    });

    updateWordCount(editor);

    return () => {
      editor?.destroy();
    };
  });

  function updateWordCount(ed: Editor) {
    const text = ed.state.doc.textContent;
    const words = text
      .split(/\s+/)
      .filter((w) => w.length > 0).length;
    wordCount = words;
    readingTime = `${Math.max(1, Math.ceil(words / 200))} min read`;
  }

  function handleSlashCommand(command: string) {
    showSlashMenu = false;
    if (!editor) return;

    // Delete the "/" character that triggered the menu
    const { from } = editor.state.selection;
    editor.chain().focus().deleteRange({ from: from - 1, to: from }).run();

    switch (command) {
      case "paragraph":
        editor.chain().focus().setParagraph().run();
        break;
      case "heading1":
        editor.chain().focus().toggleHeading({ level: 1 }).run();
        break;
      case "heading2":
        editor.chain().focus().toggleHeading({ level: 2 }).run();
        break;
      case "heading3":
        editor.chain().focus().toggleHeading({ level: 3 }).run();
        break;
      case "bulletList":
        editor.chain().focus().toggleBulletList().run();
        break;
      case "orderedList":
        editor.chain().focus().toggleOrderedList().run();
        break;
      case "taskList":
        editor.chain().focus().toggleTaskList().run();
        break;
      case "blockquote":
        editor.chain().focus().toggleBlockquote().run();
        break;
      case "codeBlock":
        editor.chain().focus().toggleCodeBlock().run();
        break;
      case "horizontalRule":
        editor.chain().focus().setHorizontalRule().run();
        break;
      case "image": {
        const url = prompt("Image URL:");
        if (url) editor.chain().focus().setImage({ src: url }).run();
        break;
      }
      case "table":
        editor
          .chain()
          .focus()
          .insertTable({ rows: 3, cols: 3, withHeaderRow: true })
          .run();
        break;
    }
  }
</script>

<div class="rounded-lg border bg-background">
  {#if editor}
    <EditorToolbar {editor} />
  {/if}

  <div bind:this={editorElement} class="relative"></div>

  {#if showSlashMenu}
    <SlashMenu
      x={slashMenuPos.x}
      y={slashMenuPos.y}
      onselect={handleSlashCommand}
      onclose={() => (showSlashMenu = false)}
    />
  {/if}

  <!-- Footer -->
  <div
    class="flex items-center justify-between border-t px-4 py-2 text-xs text-muted-foreground"
  >
    <span>{wordCount} words</span>
    <span>{readingTime}</span>
  </div>
</div>
