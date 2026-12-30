<script lang="ts">
  import { adminAddress, navigate } from "$lib/router";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import { ArrowRightLeft } from "@lucide/svelte";
</script>

{#if adminAddress.shared}
  <DropdownMenu.Item onSelect={() => navigate("/login?add=1")}>
    <ArrowRightLeft class="size-4" />
    Switch organization
  </DropdownMenu.Item>
{/if}
