import type { ExtensionNodeType } from "$lib/api/extensions";
import { extensionNodeSupportLevel } from "./extension-nodes";

export type BlockEditorGridAction = "addColumn" | "removeColumn" | "deleteGrid";

export type BlockEditorTableAction =
  | "addRowBefore"
  | "addRowAfter"
  | "deleteRow"
  | "addColumnBefore"
  | "addColumnAfter"
  | "deleteColumn"
  | "toggleHeaderRow"
  | "deleteTable";

export type BlockEditorToolbarAction =
  | "undo"
  | "redo"
  | "bold"
  | "italic"
  | "underline"
  | "strike"
  | "highlight"
  | "mention"
  | "inlineMath"
  | "subscript"
  | "superscript"
  | "inlineCode"
  | "toggleLink"
  | "alignLeft"
  | "alignCenter"
  | "alignRight"
  | "heading1"
  | "heading2"
  | "heading3"
  | "bulletList"
  | "orderedList"
  | "taskList"
  | "blockquote"
  | "codeBlock"
  | "divider"
  | "insertImage"
  | "insertAudio"
  | "insertFile"
  | "insertEmbed"
  | "insertTwitch"
  | "insertTable"
  | "insertGrid";

export type BlockEditorSlashCommandId =
  | "paragraph"
  | "heading1"
  | "heading2"
  | "heading3"
  | "bulletList"
  | "orderedList"
  | "taskList"
  | "blockquote"
  | "codeBlock"
  | "horizontalRule"
  | "image"
  | "audio"
  | "file"
  | "embed"
  | "twitch"
  | "table"
  | "grid"
  | "details"
  | "youtube"
  | "mermaid"
  | "blockMath"
  | string;

export type BlockEditorSelectedImage = {
  src: string;
  alt?: string;
  assetId?: string;
};

export type BlockEditorSelectedExtensionBlock = {
  kind: "callout" | "button" | "placeholder";
  attrs: Record<string, unknown>;
  displayLabel: string;
  extensionKey?: string;
  supportLevel?: "complete" | "partial" | "unsupported";
};

export type BlockEditorToolbarState = {
  active: Partial<Record<BlockEditorToolbarAction, boolean>>;
  visible: Partial<Record<BlockEditorToolbarAction, boolean>>;
  disabled: Partial<Record<BlockEditorToolbarAction, boolean>>;
};

export type BlockEditorCommandDefinition = {
  id: BlockEditorSlashCommandId;
  label: string;
  description: string;
  blockType: string | null;
  group: "basic" | "lists" | "media" | "layout" | "custom";
  icon:
    | "paragraph"
    | "heading1"
    | "heading2"
    | "heading3"
    | "bulletList"
    | "orderedList"
    | "taskList"
    | "blockquote"
    | "codeBlock"
    | "horizontalRule"
    | "image"
    | "audio"
    | "file"
    | "embed"
    | "table"
    | "grid"
    | "details"
    | "youtube"
    | "twitch"
    | "mermaid"
    | "blockMath"
    | "callout"
    | "button";
};

export const BUILTIN_BLOCK_EDITOR_COMMANDS: BlockEditorCommandDefinition[] = [
  { id: "paragraph", label: "Paragraph", description: "Plain text block", blockType: "paragraph", group: "basic", icon: "paragraph" },
  { id: "heading1", label: "Heading 1", description: "Large section heading", blockType: "heading", group: "basic", icon: "heading1" },
  { id: "heading2", label: "Heading 2", description: "Medium section heading", blockType: "heading", group: "basic", icon: "heading2" },
  { id: "heading3", label: "Heading 3", description: "Small section heading", blockType: "heading", group: "basic", icon: "heading3" },
  { id: "blockquote", label: "Quote", description: "Quoted passage with optional citation", blockType: "quote", group: "basic", icon: "blockquote" },
  { id: "details", label: "Details", description: "Expandable summary with nested content", blockType: "details", group: "basic", icon: "details" },
  { id: "codeBlock", label: "Code Block", description: "Syntax highlighted code", blockType: "code", group: "basic", icon: "codeBlock" },
  { id: "blockMath", label: "Math block", description: "Display LaTeX mathematics", blockType: "blockMath", group: "basic", icon: "blockMath" },
  { id: "horizontalRule", label: "Divider", description: "Horizontal rule", blockType: "divider", group: "basic", icon: "horizontalRule" },
  { id: "bulletList", label: "Bullet List", description: "Unordered list", blockType: "list", group: "lists", icon: "bulletList" },
  { id: "orderedList", label: "Numbered List", description: "Ordered list", blockType: "list", group: "lists", icon: "orderedList" },
  { id: "taskList", label: "Task List", description: "Checklist with checkboxes", blockType: "list", group: "lists", icon: "taskList" },
  { id: "image", label: "Image", description: "Open the asset library or paste/drop image files to upload", blockType: "image", group: "media", icon: "image" },
  { id: "audio", label: "Audio", description: "Insert an uploaded audio file or hosted audio URL", blockType: "audio", group: "media", icon: "audio" },
  { id: "file", label: "Attachment", description: "Insert PDFs, documents, and downloadable files", blockType: "file", group: "media", icon: "file" },
  { id: "embed", label: "Embed", description: "Embed a supported external provider such as CodePen or GitHub Gist", blockType: "embed", group: "media", icon: "embed" },
  { id: "youtube", label: "YouTube", description: "Embed a YouTube video", blockType: "youtube", group: "media", icon: "youtube" },
  { id: "twitch", label: "Twitch", description: "Embed a Twitch video, clip, or channel", blockType: "twitch", group: "media", icon: "twitch" },
  { id: "table", label: "Table", description: "Insert a table", blockType: "table", group: "layout", icon: "table" },
  { id: "grid", label: "Grid", description: "Responsive multi-column layout", blockType: "grid", group: "layout", icon: "grid" },
  { id: "mermaid", label: "Mermaid", description: "Diagram block rendered from Mermaid source", blockType: "mermaid", group: "layout", icon: "mermaid" },
];

export const BLOCK_EDITOR_HEADING_ACTIONS: BlockEditorToolbarAction[] = [
  "heading1",
  "heading2",
  "heading3",
];

export const BLOCK_EDITOR_FORMAT_ACTIONS: BlockEditorToolbarAction[] = [
  "bold",
  "italic",
  "underline",
  "strike",
  "highlight",
  "mention",
  "inlineMath",
  "subscript",
  "superscript",
  "inlineCode",
];

export const BLOCK_EDITOR_ALIGNMENT_ACTIONS: BlockEditorToolbarAction[] = [
  "alignLeft",
  "alignCenter",
  "alignRight",
];

export const BLOCK_EDITOR_BLOCK_ACTIONS: BlockEditorToolbarAction[] = [
  "bulletList",
  "orderedList",
  "taskList",
  "blockquote",
  "codeBlock",
  "divider",
];

export const BLOCK_EDITOR_INSERT_ACTIONS: BlockEditorToolbarAction[] = [
  "insertImage",
  "insertAudio",
  "insertFile",
  "insertEmbed",
  "insertTwitch",
  "insertTable",
  "insertGrid",
];

export function blockEditorCommandAllowedBlockType(
  command: BlockEditorSlashCommandId | BlockEditorToolbarAction,
): string | null {
  switch (command) {
    case "undo":
    case "redo":
    case "bold":
    case "italic":
    case "underline":
    case "strike":
    case "highlight":
    case "mention":
    case "inlineMath":
    case "subscript":
    case "superscript":
    case "inlineCode":
    case "toggleLink":
    case "alignLeft":
    case "alignCenter":
    case "alignRight":
      return null;
    case "heading1":
    case "heading2":
    case "heading3":
      return "heading";
    case "bulletList":
    case "orderedList":
    case "taskList":
      return "list";
    case "blockquote":
      return "quote";
    case "codeBlock":
      return "code";
    case "horizontalRule":
    case "divider":
      return "divider";
    case "insertImage":
    case "image":
      return "image";
    case "insertAudio":
    case "audio":
      return "audio";
    case "insertFile":
    case "file":
      return "file";
    case "insertEmbed":
    case "embed":
      return "embed";
    case "insertTwitch":
    case "twitch":
      return "twitch";
    case "insertTable":
    case "table":
      return "table";
    case "insertGrid":
    case "grid":
      return "grid";
    case "details":
      return "details";
    case "youtube":
      return "youtube";
    case "mermaid":
      return "mermaid";
    case "blockMath":
      return "blockMath";
    case "paragraph":
      return "paragraph";
    default:
      return typeof command === "string" ? command : null;
  }
}

export function isBlockEditorCommandAllowed(
  command: BlockEditorSlashCommandId | BlockEditorToolbarAction,
  allowedNodes: string[] | undefined,
): boolean {
  if (!allowedNodes || allowedNodes.length === 0) return true;
  const blockType = blockEditorCommandAllowedBlockType(command);
  if (!blockType) return true;
  return new Set(allowedNodes.map((item) => item.toLowerCase())).has(blockType.toLowerCase());
}

export function buildBlockEditorCommandDefinitions(
  customNodes: ExtensionNodeType[],
): BlockEditorCommandDefinition[] {
  return [
    ...BUILTIN_BLOCK_EDITOR_COMMANDS,
    ...customNodes
      .filter((node) => extensionNodeSupportLevel(node) === "complete")
      .map<BlockEditorCommandDefinition>((node) => ({
        id: node.key,
        label: node.editor_label || node.name,
        description: node.description,
        blockType: node.key,
        group: "custom",
        icon: node.style === "button" ? "button" : "callout",
      })),
  ];
}
