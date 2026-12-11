<script lang="ts">
  import type { FingerMethod } from "./fingers.ts";

  let {
    method,
    onToggle,
  }: {
    method: FingerMethod;
    onToggle: (m: FingerMethod) => void;
  } = $props();

  let dialog = $state<HTMLDialogElement>();

  function open() {
    dialog?.showModal();
  }

  function close() {
    dialog?.close();
  }
</script>

<div class="flex items-center gap-2">
  <div class="join">
    <button
      class="btn btn-sm join-item {method === 'regular' ? 'btn-primary' : 'btn-ghost'}"
      onclick={() => onToggle("regular")}
    >
      Regular
    </button>
    <button
      class="btn btn-sm join-item {method === 'alternative' ? 'btn-primary' : 'btn-ghost'}"
      onclick={() => onToggle("alternative")}
    >
      Alternative
    </button>
  </div>
  <button
    class="btn btn-circle btn-ghost btn-xs"
    aria-label="About finger positioning"
    onclick={open}
  >
    ?
  </button>
</div>

<dialog bind:this={dialog} class="modal">
  <div class="modal-box max-w-md text-left">
    {#if method === "regular"}
      <h3 class="text-lg font-bold">Regular finger positioning</h3>
      <p class="mt-2 text-sm text-base-content/80">
        Standard touch typing. The fingers rest on the home row
        <kbd class="kbd kbd-sm">A</kbd> <kbd class="kbd kbd-sm">S</kbd>
        <kbd class="kbd kbd-sm">D</kbd> <kbd class="kbd kbd-sm">F</kbd> /
        <kbd class="kbd kbd-sm">J</kbd> <kbd class="kbd kbd-sm">K</kbd>
        <kbd class="kbd kbd-sm">L</kbd> <kbd class="kbd kbd-sm">;</kbd>, and each
        finger works its own column of keys.
      </p>
    {:else}
      <h3 class="text-lg font-bold">Alternative finger positioning</h3>
      <p class="mt-2 text-sm text-base-content/80">
        Stamina-style positioning. The fingers rest on the home keys
        <kbd class="kbd kbd-sm">S</kbd> <kbd class="kbd kbd-sm">D</kbd>
        <kbd class="kbd kbd-sm">F</kbd> <kbd class="kbd kbd-sm">V</kbd> /
        <kbd class="kbd kbd-sm">N</kbd> <kbd class="kbd kbd-sm">J</kbd>
        <kbd class="kbd kbd-sm">K</kbd> <kbd class="kbd kbd-sm">L</kbd>: the
        index fingers rest one key lower for a more natural hand angle.
      </p>
      <p class="mt-2 text-xs text-base-content/60">
        Based on the alternative finger positioning of the Stamina typing tutor
        by Alexey Kazantsev (typingsoft.com/typing.htm).
      </p>
    {/if}
    <div class="modal-action">
      <button class="btn btn-sm" onclick={close}>Close</button>
    </div>
  </div>
  <form method="dialog" class="modal-backdrop">
    <button>close</button>
  </form>
</dialog>
