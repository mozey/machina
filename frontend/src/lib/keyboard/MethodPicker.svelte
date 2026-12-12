<script lang="ts">
  import type { FingerMethod } from "./fingers.ts";

  const STAMINA_URL = "https://typingsoft.com/typing.htm";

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

  // Open the attribution link in the system browser instead of navigating the
  // webview away from the app. In a plain browser (no Wails runtime) the call
  // fails and window.open takes over.
  async function openStaminaPage(event: MouseEvent) {
    event.preventDefault();
    try {
      const { Browser } = await import("@wailsio/runtime");
      await Browser.OpenURL(STAMINA_URL);
    } catch {
      window.open(STAMINA_URL, "_blank", "noopener,noreferrer");
    }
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
    <button
      class="btn btn-sm join-item {method === 'mozey' ? 'btn-primary' : 'btn-ghost'}"
      onclick={() => onToggle("mozey")}
    >
      Mozey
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
    {:else if method === "alternative"}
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
        by Alexey Kazantsev
        (<a
          href={STAMINA_URL}
          class="link"
          title="Opens in your browser"
          onclick={openStaminaPage}
        >typingsoft.com/typing.htm</a>).
      </p>
    {:else}
      <h3 class="text-lg font-bold">Mozey finger positioning</h3>
      <p class="mt-2 text-sm text-base-content/80">
        A variation on the alternative positioning, with the same home keys
        <kbd class="kbd kbd-sm">S</kbd> <kbd class="kbd kbd-sm">D</kbd>
        <kbd class="kbd kbd-sm">F</kbd> <kbd class="kbd kbd-sm">V</kbd> /
        <kbd class="kbd kbd-sm">N</kbd> <kbd class="kbd kbd-sm">J</kbd>
        <kbd class="kbd kbd-sm">K</kbd> <kbd class="kbd kbd-sm">L</kbd> but
        shifted zone boundaries: the left index takes
        <kbd class="kbd kbd-sm">G</kbd> (the left middle keeps
        <kbd class="kbd kbd-sm">T</kbd>), the right index takes
        <kbd class="kbd kbd-sm">6</kbd>
        <kbd class="kbd kbd-sm">Y</kbd> <kbd class="kbd kbd-sm">H</kbd>, the
        right middle takes <kbd class="kbd kbd-sm">M</kbd>, and the right ring
        takes <kbd class="kbd kbd-sm">8</kbd>.
      </p>
      <p class="mt-2 text-xs text-base-content/60">
        Based on the alternative finger positioning of the Stamina typing tutor
        by Alexey Kazantsev
        (<a
          href={STAMINA_URL}
          class="link"
          title="Opens in your browser"
          onclick={openStaminaPage}
        >typingsoft.com/typing.htm</a>).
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
