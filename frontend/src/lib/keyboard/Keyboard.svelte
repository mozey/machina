<script lang="ts">
  import { ANSI } from "./layout.ts";
  import { layoutPositions } from "./geometry.ts";
  import { createKeyboardState } from "./state.ts";
  import { zoneCodesForChar, type FingerMethod } from "./fingers.ts";

  let {
    nextChar = null,
    method = "regular",
  }: {
    /** Next character to type; null hides the finger hint entirely. */
    nextChar?: string | null;
    method?: FingerMethod;
  } = $props();

  // Unit-grid scale: 1 key unit rendered at this many SVG pixels.
  const UNIT = 48;
  const GAP = 4;
  const PADDING = 8;
  const ROW_HEIGHT = UNIT;

  const keyboard = createKeyboardState();
  const rows = layoutPositions(ANSI);

  // Work zone of the finger that types the next character; null when no next
  // character is known or it is not producible on the layout. The finger-name
  // label is rendered by the parent (App.svelte), beside the keyboard.
  const zone = $derived(zoneCodesForChar(nextChar ?? "", method));
  const zoneSet = $derived(zone ? new Set(zone) : null);

  const maxWidth = Math.max(
    ...rows.map((row) => row[row.length - 1].x + row[row.length - 1].w),
  );
  const width = PADDING * 2 + maxWidth * UNIT;
  const height = PADDING * 2 + rows.length * ROW_HEIGHT;

  // Svelte-reactive mirror of the pure state. Reassigned after every mutation
  // so the view re-renders; the Set-backed state stays the source of truth.
  let pressed = $state<readonly string[]>([]);

  function refresh() {
    pressed = keyboard.pressedCodes();
  }

  function onKeyDown(event: KeyboardEvent) {
    keyboard.down(event.code);
    refresh();
  }

  function onKeyUp(event: KeyboardEvent) {
    keyboard.up(event.code);
    refresh();
  }

  function onBlur() {
    keyboard.clear();
    refresh();
  }

  $effect(() => {
    window.addEventListener("keydown", onKeyDown);
    window.addEventListener("keyup", onKeyUp);
    window.addEventListener("blur", onBlur);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      window.removeEventListener("keyup", onKeyUp);
      window.removeEventListener("blur", onBlur);
    };
  });
</script>

<svg
  {width}
  {height}
  viewBox="0 0 {width} {height}"
  style="max-width: 100%; height: auto;"
  role="img"
  aria-label="On-screen keyboard"
>
  {#each rows as row, rowIndex}
    {#each row as pos (pos.key.code)}
      {@const x = PADDING + pos.x * UNIT}
      {@const y = PADDING + rowIndex * ROW_HEIGHT}
      {@const w = pos.w * UNIT - GAP}
      {@const active = pressed.includes(pos.key.code)}
      {@const inZone = zoneSet?.has(pos.key.code) ?? false}
      <g
        class={active
          ? "key active"
          : inZone
            ? "key zone"
            : "key"}
      >
        <rect {x} {y} width={w} height={ROW_HEIGHT - GAP} rx="6" />
        {#if pos.key.label}
          <text
            x={x + w / 2}
            y={y + (ROW_HEIGHT - GAP) / 2}
            text-anchor="middle"
            dominant-baseline="central"
          >
            {pos.key.label}
          </text>
        {/if}
      </g>
    {/each}
  {/each}
</svg>

<style>
  .key rect {
    fill: #3f3f46;
    stroke: #52525b;
    transition: fill 80ms ease, stroke 80ms ease;
  }

  .key text {
    fill: #e4e4e7;
    font-size: 13px;
    user-select: none;
  }

  .key.zone rect {
    fill: #52525b;
    stroke: #fbbf24;
    stroke-width: 1.5;
  }

  .key.zone text {
    fill: #ffffff;
  }

  /* Declared after .key.zone so the pressed-key yellow stays dominant. */
  .key.active rect {
    fill: #fbbf24;
    stroke: #fbbf24;
  }

  .key.active text {
    fill: #1c1917;
  }
</style>
