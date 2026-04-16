<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import * as Card from "$lib/components/ui/card";
  import EntryCompareSurface from "$lib/components/entries/EntryCompareSurface.svelte";
  import { AlertCircle, Copy, Loader2, MessageSquareText } from "@lucide/svelte";
  import type { PresenceUser } from "$lib/api/collaboration";
  import type { ReviewThread, ReviewThreadTargetSummary, EntryVersion } from "$lib/api/content";
  import type { ExtensionBlockType } from "$lib/api/extensions";
  import type { CollectionField } from "$lib/api/spaces";

  let {
    reviewCompareMode = "",
    emphasizedFieldNames = [],
    selectedFieldName = "",
    focusedThreadId = "",
    compactMode = false,
    reviewLayout = "side-by-side",
    reviewLoading = false,
    leftVersion = null,
    rightVersion = null,
    compareFields = [],
    fallbackFields = [],
    customBlocks = [],
    leftLabel = "Earlier",
    rightLabel = "Later",
    selectedFieldCollaborators = [],
    focusedThreadCollaborators = [],
    reviewThreads = [],
    emphasizedTargets = [],
    onfocusfirstblocker,
    onopenblockerreview,
    onopenfocusedthread,
    onsetlayout,
    onselectfield,
    onopenfield,
    onreviewfield,
    onapplynextsuggestion,
    onapplynextsuggestionandresolve,
    onapplythreadsuggestion,
    onapplythreadsuggestionandresolve,
    onrejectthreadsuggestion,
    onresolvereviewthread,
    onmarksuggestionpending,
    onopenthread,
  }: {
    reviewCompareMode?: "" | "versions" | "draft_live" | "translation";
    emphasizedFieldNames?: string[];
    selectedFieldName?: string;
    focusedThreadId?: string;
    compactMode?: boolean;
    reviewLayout?: "side-by-side" | "stacked";
    reviewLoading?: boolean;
    leftVersion?: EntryVersion | null;
    rightVersion?: EntryVersion | null;
    compareFields?: CollectionField[];
    fallbackFields?: CollectionField[];
    customBlocks?: ExtensionBlockType[];
    leftLabel?: string;
    rightLabel?: string;
    selectedFieldCollaborators?: PresenceUser[];
    focusedThreadCollaborators?: PresenceUser[];
    reviewThreads?: ReviewThread[];
    emphasizedTargets?: ReviewThreadTargetSummary[];
    onfocusfirstblocker?: () => void;
    onopenblockerreview?: () => void;
    onopenfocusedthread?: () => void;
    onsetlayout?: (layout: "side-by-side" | "stacked") => void;
    onselectfield?: (fieldName: string) => void;
    onopenfield?: (fieldName: string) => void;
    onreviewfield?: (fieldName: string) => void;
    onapplynextsuggestion?: (fieldName: string) => void;
    onapplynextsuggestionandresolve?: (fieldName: string) => void;
    onapplythreadsuggestion?: (threadId: string) => void;
    onapplythreadsuggestionandresolve?: (threadId: string) => void;
    onrejectthreadsuggestion?: (threadId: string) => void;
    onresolvereviewthread?: (threadId: string) => void;
    onmarksuggestionpending?: (threadId: string) => void;
    onopenthread?: (threadId: string) => void;
  } = $props();

  let description = $derived(
    reviewCompareMode === "draft_live"
      ? "Compare the live baseline against the current shared draft. The draft side stays in sync while you keep editing."
      : reviewCompareMode === "translation"
        ? "Compare the current shared draft against another locale without leaving the editor."
        : "Compare saved versions inside the editor workspace.",
  );

  let compareSurfaceFields = $derived(compareFields.length > 0 ? compareFields : fallbackFields);
  let showLiveDraftSyncBadge = $derived(
    reviewCompareMode === "draft_live" || reviewCompareMode === "translation",
  );
  let hasBlockers = $derived(emphasizedFieldNames.length > 0);
  let focusedFieldIsBlocker = $derived(
    Boolean(selectedFieldName && emphasizedFieldNames.includes(selectedFieldName)),
  );
  let effectiveLayout = $derived(compactMode ? "stacked" : reviewLayout);
</script>

<Card.Root>
  <Card.Header>
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <Card.Title>Review Surface</Card.Title>
        <Card.Description>{description}</Card.Description>
        {#if hasBlockers}
          <div class="mt-2 flex flex-wrap items-center gap-2">
            <Badge variant="secondary">
              {emphasizedFieldNames.length} blocking field{emphasizedFieldNames.length === 1 ? "" : "s"}
            </Badge>
            {#if focusedFieldIsBlocker}
              <Badge variant="outline">Focused blocker</Badge>
            {/if}
            {#if focusedThreadId}
              <Badge variant="outline">Focused thread</Badge>
            {/if}
            {#if showLiveDraftSyncBadge}
              <Badge variant="outline">Live draft sync</Badge>
            {/if}
            {#if compactMode}
              <Badge variant="outline">Compact stacked layout</Badge>
            {/if}
          </div>
        {/if}
      </div>
      <div class="flex flex-wrap items-center gap-2">
        {#if hasBlockers}
          <Button
            variant="outline"
            size="sm"
            onclick={() => onfocusfirstblocker?.()}
          >
            <AlertCircle class="mr-2 size-3.5" />
            Focus first blocker
          </Button>
          <Button
            variant="outline"
            size="sm"
            onclick={() => onopenblockerreview?.()}
          >
            <Copy class="mr-2 size-3.5" />
            Open blocker review
          </Button>
        {/if}
        {#if focusedThreadId}
          <Button
            variant="outline"
            size="sm"
            onclick={() => onopenfocusedthread?.()}
          >
            <MessageSquareText class="mr-2 size-3.5" />
            Open focused thread
          </Button>
        {/if}
        {#if compactMode}
          <Badge variant="outline">Stacked compare on smaller screens</Badge>
        {:else}
          <Button
            variant={reviewLayout === "side-by-side" ? "default" : "outline"}
            size="sm"
            onclick={() => onsetlayout?.("side-by-side")}
          >
            Side by Side
          </Button>
          <Button
            variant={reviewLayout === "stacked" ? "default" : "outline"}
            size="sm"
            onclick={() => onsetlayout?.("stacked")}
          >
            Stacked
          </Button>
        {/if}
      </div>
    </div>
  </Card.Header>
  <Card.Content>
    {#if reviewLoading || !leftVersion || !rightVersion}
      <div class="flex items-center justify-center py-12">
        <Loader2 class="size-5 animate-spin text-muted-foreground" />
      </div>
    {:else}
      <EntryCompareSurface
        fields={compareSurfaceFields}
        leftVersion={leftVersion}
        rightVersion={rightVersion}
        customBlocks={customBlocks}
        layout={effectiveLayout}
        leftLabel={leftLabel}
        rightLabel={rightLabel}
        selectedFieldName={selectedFieldName}
        focusedThreadId={focusedThreadId}
        selectedFieldCollaborators={selectedFieldCollaborators}
        focusedThreadCollaborators={focusedThreadCollaborators}
        reviewThreads={reviewThreads}
        emphasizedFieldNames={emphasizedFieldNames}
        emphasizedTargets={emphasizedTargets}
        onselectfield={(event) => onselectfield?.(event)}
        onopenfield={(event) => onopenfield?.(event)}
        onreviewfield={(event) => onreviewfield?.(event)}
        onapplynextsuggestion={(event) => onapplynextsuggestion?.(event)}
        onapplynextsuggestionandresolve={(event) => onapplynextsuggestionandresolve?.(event)}
        onapplythreadsuggestion={(event) => onapplythreadsuggestion?.(event)}
        onapplythreadsuggestionandresolve={(event) => onapplythreadsuggestionandresolve?.(event)}
        onrejectthreadsuggestion={(event) => onrejectthreadsuggestion?.(event)}
        onresolvereviewthread={(event) => onresolvereviewthread?.(event)}
        onmarksuggestionpending={(event) => onmarksuggestionpending?.(event)}
        onopenthread={(event) => onopenthread?.(event)}
      />
    {/if}
  </Card.Content>
</Card.Root>
