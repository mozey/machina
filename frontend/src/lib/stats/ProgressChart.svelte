<script lang="ts">
  import {
    computeChartGeometry,
    DEFAULT_MARGIN,
    nearestPoint,
    type ChartResult,
  } from "./chart.ts";

  let {
    results,
    lessonTitle,
  }: {
    results: ChartResult[];
    lessonTitle: (id: string) => string;
  } = $props();

  // Fixed logical viewBox; the SVG scales to its container width and the
  // mouse position is mapped back into these coordinates on hover. The 8:3
  // aspect keeps the rendered height (~276px at the stats card width) within
  // the fixed 1100×780 window alongside the scrollable history table.
  const W = 640;
  const H = 240;

  const geometry = $derived(computeChartGeometry(results, W, H));

  const plot = {
    left: DEFAULT_MARGIN.left,
    right: W - DEFAULT_MARGIN.right,
    top: DEFAULT_MARGIN.top,
    bottom: H - DEFAULT_MARGIN.bottom,
  };

  let hover = $state<{ x: number; y: number } | null>(null);

  function onMove(event: MouseEvent) {
    const svg = event.currentTarget as SVGSVGElement;
    const rect = svg.getBoundingClientRect();
    hover = {
      x: (event.clientX - rect.left) * (W / rect.width),
      y: (event.clientY - rect.top) * (H / rect.height),
    };
  }

  function onLeave() {
    hover = null;
  }

  const inPlot = $derived(
    geometry !== null && hover !== null &&
    hover.x >= plot.left && hover.x <= plot.right &&
    hover.y >= plot.top && hover.y <= plot.bottom,
  );

  const nearest = $derived(inPlot ? nearestPoint(geometry, hover!.x) : null);

  // Tooltip placement: above the crosshair intersection, flipped to keep the
  // box inside the chart when hovering the right-hand side.
  const tooltipLeft = $derived(hover === null ? 0 : (hover.x / W) * 100);
  const tooltipFlip = $derived(hover !== null && hover.x > W * 0.75);
</script>

{#if geometry}
  <div class="w-full">
    <div class="mb-1 flex items-center justify-center gap-4 text-xs">
      <span class="flex items-center gap-1 text-success">
        <span class="inline-block h-2 w-2 rounded-full bg-current"></span> WPM
      </span>
      <span class="flex items-center gap-1 text-primary">
        <span class="inline-block h-2 w-2 rounded-full bg-current"></span> Accuracy
      </span>
    </div>

    <div class="relative">
      <!-- svelte-ignore a11y_no_static_element_interactions, a11y_mouse_events_have_key_events -->
      <svg
        viewBox="0 0 {W} {H}"
        class="w-full"
        role="img"
        aria-label="WPM and accuracy over time"
        onmousemove={onMove}
        onmouseleave={onLeave}
      >
        <!-- Axes -->
        <line
          x1={plot.left} y1={plot.top} x2={plot.left} y2={plot.bottom}
          class="stroke-current text-base-content" stroke-opacity="0.2"
        />
        <line
          x1={plot.right} y1={plot.top} x2={plot.right} y2={plot.bottom}
          class="stroke-current text-base-content" stroke-opacity="0.2"
        />
        <line
          x1={plot.left} y1={plot.bottom} x2={plot.right} y2={plot.bottom}
          class="stroke-current text-base-content" stroke-opacity="0.2"
        />

        <!-- Tick labels: WPM left, accuracy right, time bottom -->
        {#each geometry.wpmTicks as t (t.value)}
          <text
            x={plot.left - 6} y={t.px + 3}
            class="fill-current text-base-content" fill-opacity="0.6"
            font-size="10" text-anchor="end"
          >
            {t.label}
          </text>
        {/each}
        {#each geometry.accTicks as t (t.value)}
          <text
            x={plot.right + 6} y={t.px + 3}
            class="fill-current text-base-content" fill-opacity="0.6"
            font-size="10" text-anchor="start"
          >
            {t.label}
          </text>
        {/each}
        {#each geometry.xTicks as t, i (i)}
          <text
            x={t.px} y={plot.bottom + 14}
            class="fill-current text-base-content" fill-opacity="0.6"
            font-size="10" text-anchor="middle"
          >
            {t.label}
          </text>
        {/each}

        <!-- Series -->
        <polyline
          points={geometry.accPath}
          class="stroke-current text-primary" fill="none" stroke-width="1.5"
        />
        <polyline
          points={geometry.wpmPath}
          class="stroke-current text-success" fill="none" stroke-width="1.5"
        />

        <!-- Dots -->
        {#each geometry.points as p, i (i)}
          <circle cx={p.x} cy={p.yAcc} r="2.5" class="fill-current text-primary" />
          <circle cx={p.x} cy={p.yWpm} r="2.5" class="fill-current text-success" />
        {/each}

        <!-- Crosshair + nearest-point highlight -->
        {#if inPlot && hover}
          <line
            x1={hover.x} y1={plot.top} x2={hover.x} y2={plot.bottom}
            class="stroke-current text-base-content" stroke-opacity="0.4"
            stroke-width="1" stroke-dasharray="3 3"
          />
          <line
            x1={plot.left} y1={hover.y} x2={plot.right} y2={hover.y}
            class="stroke-current text-base-content" stroke-opacity="0.4"
            stroke-width="1" stroke-dasharray="3 3"
          />
        {/if}
        {#if nearest}
          <circle cx={nearest.x} cy={nearest.yAcc} r="4.5" class="fill-current text-primary" />
          <circle cx={nearest.x} cy={nearest.yWpm} r="4.5" class="fill-current text-success" />
        {/if}
      </svg>

      {#if inPlot && nearest && hover}
        <div
          class="pointer-events-none absolute z-10 rounded bg-base-100 px-2 py-1 text-xs shadow-xl"
          style:left="{tooltipLeft}%"
          style:top="{(hover.y / H) * 100}%"
          style:transform="{tooltipFlip
            ? 'translate(calc(-100% - 8px), calc(-100% - 8px))'
            : 'translate(8px, calc(-100% - 8px))'}"
        >
          <p class="whitespace-nowrap">{new Date(nearest.result.completedAt).toLocaleString()}</p>
          <p class="max-w-48 truncate text-base-content/60">
            {lessonTitle(nearest.result.lessonId)}
          </p>
          <p class="whitespace-nowrap">
            <span class="text-success">{nearest.result.wpm} WPM</span>
            · <span class="text-primary">{nearest.result.accuracyPct}%</span>
          </p>
        </div>
      {/if}
    </div>
  </div>
{/if}
