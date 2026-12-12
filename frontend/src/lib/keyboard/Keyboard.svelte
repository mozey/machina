<script lang="ts">
  import { ANSI, type Finger } from "./layout.ts";
  import { layoutPositions } from "./geometry.ts";
  import { createKeyboardState } from "./state.ts";
  import { fingersForChar, zoneCodesForChar, type FingerMethod } from "./fingers.ts";
  import { HANDS, HAND_BOX, handTilt } from "./hands.ts";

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

  // Fingers that may type the next character; outlines on the wireframe hands.
  // Thumb keys activate both thumbs — either can press the spacebar.
  const activeFingers = $derived(fingersForChar(nextChar ?? "", method));

  const maxWidth = Math.max(
    ...rows.map((row) => row[row.length - 1].x + row[row.length - 1].w),
  );

  // Hand areas flank the keyboard: ~3 key units each, separated by a half-unit
  // gap so the hands never crowd the outer column, even when tilted inwards.
  const HAND_SCALE = 1.02;
  const handArea = 3 * UNIT;
  const handGap = 0.5 * UNIT;
  const handWidth = HAND_BOX.width * HAND_SCALE;
  const keyboardX = PADDING + handArea + handGap;
  const width = PADDING * 2 + (handArea + handGap) * 2 + maxWidth * UNIT;
  const height = PADDING * 2 + rows.length * ROW_HEIGHT;
  // Center each hand vertically in the keyboard's inner height.
  const handY = PADDING + (rows.length * ROW_HEIGHT - HAND_BOX.height * HAND_SCALE) / 2;
  const handX = (side: "left" | "right") =>
    side === "left"
      ? PADDING + (handArea - handWidth) / 2
      : keyboardX + maxWidth * UNIT + handGap + (handArea - handWidth) / 2;
  const handSides: readonly ("left" | "right")[] = ["left", "right"];

  // The method's hand tilt (straight vs bent wrist) is baked into the paths.
  const hands = $derived(HANDS[method]);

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
  {#each handSides as side (side)}
    <g
      class="hand"
      aria-hidden="true"
      transform="translate({handX(side)} {handY}) scale({HAND_SCALE})"
    >
      <path class="forearm" d={hands[side].forearm} />
      <path class="palm" d={hands[side].palm} />
      {#each Object.entries(hands[side].fingers) as [finger, d] (finger)}
        <path
          class={activeFingers?.includes(finger as Finger)
            ? "finger finger-active"
            : "finger"}
          {d}
        />
      {/each}
    </g>
  {/each}
  {#each rows as row, rowIndex}
    {#each row as pos (pos.key.code)}
      {@const x = keyboardX + pos.x * UNIT}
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
  .hand path {
    fill: none;
    stroke: #52525b;
    stroke-width: 1.5;
    stroke-linecap: round;
    stroke-linejoin: round;
    transition: stroke 80ms ease;
  }

  /* Same yellow as the key zone highlight; outline only, never a fill, so the
     pressed-key yellow stays dominant. */
  .hand path.finger-active {
    stroke: #fbbf24;
  }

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
