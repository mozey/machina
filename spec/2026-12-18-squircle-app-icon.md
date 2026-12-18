# Squircle app icon (match macOS Dock conventions)

Status: draft
Created: 2026-12-18

## Context

The machina app icon is a full-bleed circle (a coin seen in perspective: gunmetal rim, dark machined field, amber "M"). Almost every other macOS app shows a square-ish icon with rounded corners — the Big Sur "squircle". macOS does **not** mask app icons to a shape; it renders the artwork as-is. The squircle look is baked into each app's icon artwork, so machina must draw its own squircle. Apple's macOS icon grid: a 1024×1024 canvas with an 824×824 body centered in it (100 px transparent margins on every side) and a corner radius of ≈185.4 px.

### Icon pipeline (verified in this session)

The single source of truth is `build/appicon.icon/Assets/wails_icon_vector.svg` (1024×1024 viewBox). It feeds two render paths, both driven by `wails3 generate icons` (defined in `build/Taskfile.yml`, target `generate:icons`):

1. It rasterizes `build/appicon.png` into `build/darwin/icons.icns` and `build/windows/icon.ico`.
2. On macOS it also compiles the Icon Composer bundle `build/appicon.icon/` (whose only layer is that same SVG, per `build/appicon.icon/icon.json`) into `build/darwin/Assets.car`.

`build/darwin/Info.plist` sets both `CFBundleIconFile=icons` and `CFBundleIconName=appicon`; on macOS 11+ `CFBundleIconName` (i.e. `Assets.car`) wins, so path 2 is what the Dock actually displays. Updating the one SVG fixes both paths. The packaged app copies `icons.icns` and `Assets.car` into `machina.app/Contents/Resources` (`build/darwin/Taskfile.yml`), and the DMG volume icon reuses `icons.icns`.

### Rasterizer (verified in this session)

No system SVG rasterizer is installed (no `rsvg-convert`, `magick`, `inkscape`, `resvg`). The repo is Deno-based (no Node/npm), and Deno runs the npm package `@resvg/resvg-js` natively: rendering the current SVG through it produces a 1024×1024 PNG identical to the shipped `build/appicon.png`. So the reproducible rasterizer is a small Deno script using `npm:@resvg/resvg-js` (fetched on first run by Deno's npm support — no `package.json`, no `node_modules`).

### Design decisions

- **Keep the coin identity, re-plate it on a squircle.** Same palette and elements (gunmetal rim, dark field with faint concentric machining, amber M with relief strokes), but laid out flat and front-facing on the 824×824 squircle, like modern macOS icons. Rejected: keeping the circle and hoping macOS masks it (it does not — that is the current bug); redesigning in the Icon Composer GUI (not reproducible from the CLI, and the SVG must remain the single source for both render paths); masking to a squircle at build time (Wails has no such hook, and a circle masked by anything other than the Apple squircle curve still looks off).
- **Drop the 3D coin effects.** The edge sliver, reeded ticks, and the perspective squash (ellipses with `ry < rx`, `scale(1,0.9)`) were illusions for a circular coin viewed at an angle. A squircle plate is flat and front-facing; keeping the squash would make it look tilted.
- **No baked drop shadow.** Modern macOS renders Dock icons without shadows. Note: `build/appicon.icon/icon.json` currently sets a group shadow with `"opacity": 0.5` — see Step 4 for checking whether that leaks into `Assets.car` and zeroing it if so.
- **Red/green TDD via a Go geometry test on `build/appicon.png`** (project convention: everything is covered by tests; this guards against ever committing a full-bleed icon again). The asset is the "production code"; the test pins the Apple grid geometry.
- **Out of scope:** `build/ios/` and `build/android/` icons (not shipped platforms), `build/darwin/dmg-file-icon.*` (stock Wails DMG file artwork, unrelated to the coin), the Windows `.ico` shape (regenerated automatically by the same command; Windows 11 icons are squircle-ish too, so consistency is preserved).

## Constraints

- The SVG is the single source. Never hand-edit `build/appicon.png`, `build/darwin/icons.icns`, `build/windows/icon.ico`, or `build/darwin/Assets.car` — always regenerate from the SVG.
- `build/appicon.png` must remain a 1024×1024 RGBA PNG (Wails and the icon test require it).
- No new runtime dependencies; the only addition is the dev-time Deno npm specifier `npm:@resvg/resvg-js` used by the render script. Do not introduce `package.json`/`node_modules`/npm workflows.
- No machine-specific absolute paths in any versioned file (project rule).
- Keep the existing SVG gradient palette and the M path unchanged in spirit — the goal is the shape change, not a redesign.

## Plan

- [ ] Step 1 — Red: create `icon_test.go` at the repo root (package `main`, matching the existing root tests) with `TestAppIconGeometry`, reading `build/appicon.png` via `image/png`. Assert: (a) decoded bounds are exactly 1024×1024; (b) the four canvas corners — pixels (20,20), (1003,20), (20,1003), (1003,1003) — are fully transparent (alpha 0); (c) the four squircle edge midpoints — (512,130), (130,512), (893,512), (512,893) — are opaque (alpha ≥ 200); (d) the bounding box of all pixels with alpha ≥ 200 is roughly the Apple body: width and height each within 780–868 px (824 ± 44) and centered on the canvas within ±25 px per axis. Run `go test . -run TestAppIcon` and confirm it fails against the current circle icon (its top midpoint (512,130) is transparent and its opaque bbox is ~800×746, not square). Note: `go test` needs write access to the Go caches when sandboxed (`$GOPATH`, `$GOCACHE`).
- [ ] Step 2 — Green: rewrite `build/appicon.icon/Assets/wails_icon_vector.svg` as a flat front-facing squircle on the Apple grid. Keep `viewBox="0 0 1024 1024"` and the existing gradient ids/palette where possible. Geometry: outer squircle `rect x="100" y="100" width="824" height="824" rx="185.4"` filled with the gunmetal rim gradient (`url(#rim)`, `gradientUnits="userSpaceOnUse"` re-anchored to run top-left → bottom-right across the squircle, e.g. x1="300" y1="180" x2="724" y2="818" still works); inner field `rect x="140" y="140" width="744" height="744" rx="167"` filled with the existing radial `url(#field)`; keep the faint concentric machining strokes (as circles centered on 512,512, clipped to the inner field via a `clipPath` containing the inner rect); keep the amber M exactly as today — the three-stroke relief group (dark under-stroke, light over-stroke, `url(#amber)` main stroke) with path `M -180 180 L -180 -130 L 0 60 L 180 -130 L 180 180` at `translate(512,512)`, stroke-width 96, but **without** the `scale(1,0.9)` squash. Delete the edge sliver path, the reeded-tick ellipse, and the rim catch-light ellipse (or re-aim the catch-light along the squircle's top-left edge if it still reads well). Iterate visually until the plate reads like a native macOS icon (compare against any stock app in the Dock).
- [ ] Step 3 — Create `build/render-appicon.ts` (Deno script) that reads `build/appicon.icon/Assets/wails_icon_vector.svg`, renders it at width 1024 with `npm:@resvg/resvg-js`, and writes `build/appicon.png`:

  ```ts
  import { Resvg } from "npm:@resvg/resvg-js";

  const svg = await Deno.readTextFile(
    new URL(import.meta.resolve("./appicon.icon/Assets/wails_icon_vector.svg")),
  );
  const resvg = new Resvg(svg, { fitTo: { mode: "width", value: 1024 } });
  const png = resvg.render().asPng();
  await Deno.writeFile(new URL(import.meta.resolve("./appicon.png")), png);
  console.log("wrote build/appicon.png", png.byteLength, "bytes");
  ```

  (Resolve paths relative to the script via `import.meta.resolve` so it runs from any cwd; adjust if `import.meta.resolve` needs a `file://` unwrap — `new URL(...)` accepts the resolved URL directly for `readTextFile`, but `Deno.writeFile` needs a path or URL, so pass the `URL`.) Run `deno run -A build/render-appicon.ts` (first run downloads the npm package — network access required), then `go test . -run TestAppIcon` and confirm it passes. Visually inspect `build/appicon.png`.
- [ ] Step 4 — Regenerate the derivatives. From `build/` run exactly what the `generate:icons` task runs (or `wails3 task generate:icons` from the repo root):

  ```sh
  cd build && wails3 generate icons -input appicon.png -macfilename darwin/icons.icns -windowsfilename windows/icon.ico -iconcomposerinput appicon.icon -macassetdir darwin
  ```

  Confirm `build/darwin/icons.icns`, `build/windows/icon.ico`, and `build/darwin/Assets.car` all have fresh mtimes. Then inspect the rendered icon (e.g. `qlmanage -p build/darwin/icons.icns` or rebuild per Validation): if the `Assets.car` variant shows a baked drop shadow behind the squircle, set the group shadow `"opacity"` to `0` in `build/appicon.icon/icon.json` and re-run the command.
- [ ] Step 5 — Update `README.md`: add one row to the "Workflows that differ from standard Wails (Node/npm)" table documenting the icon workflow — editing `build/appicon.icon/Assets/wails_icon_vector.svg`, then `deno run -A build/render-appicon.ts` to regenerate `build/appicon.png`, then `wails3 task generate:icons` to regenerate the `.icns`/`.ico`/`Assets.car` (standard Wails would use Node-based tooling for this; this repo uses the Deno script). Keep the row in the existing table style.
- [ ] Step 6 — Run the full Validation section and do the manual Dock check.

## Validation

```sh
go test ./...
```

All root-package tests pass, including the new `TestAppIconGeometry`.

```sh
deno run -A build/render-appicon.ts
```

Regenerates `build/appicon.png` from the SVG without error (idempotent).

```sh
cd build && wails3 generate icons -input appicon.png -macfilename darwin/icons.icns -windowsfilename windows/icon.ico -iconcomposerinput appicon.icon -macassetdir darwin
```

Regenerates `darwin/icons.icns`, `windows/icon.ico`, and `darwin/Assets.car`.

```sh
mage builddarwin
open bin/machina.app
```

Manual checks:

1. The machina icon in the Dock is square-ish with rounded corners (squircle), visually consistent with neighbouring apps' icons — same body proportions and margins, no circle silhouette, no baked drop shadow.
2. The amber M, gunmetal rim, and dark machined field are still legible at Dock size.
3. If the Dock shows a stale icon, run `killall Dock` (macOS caches icons per bundle id) and re-check.
4. The DMG volume icon (built from `icons.icns`) shows the same squircle artwork when a release DMG is mounted.

## Deviations & notes

(The implementing agent appends here: what changed relative to the plan and why. Empty at planning time.)
