import { ANSI } from "./layout.ts";
import {
  fingerForChar,
  fingerForCode,
  fingerLabelForChar,
  fingersForChar,
  zoneCodesForChar,
} from "./fingers.ts";

function assertEquals<T>(actual: T, expected: T, msg?: string): void {
  if (JSON.stringify(actual) !== JSON.stringify(expected)) {
    throw new Error(
      `${msg ?? "assertEquals failed"}\n  expected: ${JSON.stringify(expected)}\n  actual:   ${JSON.stringify(actual)}`,
    );
  }
}

Deno.test("fingerForCode: alternative home keys", () => {
  assertEquals(fingerForCode("KeyS", "alternative"), "LP");
  assertEquals(fingerForCode("KeyD", "alternative"), "LR");
  assertEquals(fingerForCode("KeyF", "alternative"), "LM");
  assertEquals(fingerForCode("KeyV", "alternative"), "LI");
  assertEquals(fingerForCode("KeyN", "alternative"), "RI");
  assertEquals(fingerForCode("KeyJ", "alternative"), "RM");
  assertEquals(fingerForCode("KeyK", "alternative"), "RR");
  assertEquals(fingerForCode("KeyL", "alternative"), "RP");
});

Deno.test("fingerForCode: traditional mapping unchanged under regular", () => {
  assertEquals(fingerForCode("KeyS", "regular"), "LR");
  assertEquals(fingerForCode("KeyF", "regular"), "LI");
  assertEquals(fingerForCode("KeyJ", "regular"), "RI");
});

Deno.test("fingerForCode: mozey home keys match the alternative ones", () => {
  assertEquals(fingerForCode("KeyS", "mozey"), "LP");
  assertEquals(fingerForCode("KeyD", "mozey"), "LR");
  assertEquals(fingerForCode("KeyF", "mozey"), "LM");
  assertEquals(fingerForCode("KeyV", "mozey"), "LI");
  assertEquals(fingerForCode("KeyN", "mozey"), "RI");
  assertEquals(fingerForCode("KeyJ", "mozey"), "RM");
  assertEquals(fingerForCode("KeyK", "mozey"), "RR");
  assertEquals(fingerForCode("KeyL", "mozey"), "RP");
});

Deno.test("fingerForCode: mozey zone boundaries differ from alternative", () => {
  // Left index takes only G from the left middle; T stays on the left middle.
  assertEquals(fingerForCode("Digit5", "mozey"), "LM");
  assertEquals(fingerForCode("KeyT", "mozey"), "LM");
  assertEquals(fingerForCode("KeyG", "mozey"), "LI");
  // Right index takes 6 (from the left index) and Y H (from the right middle).
  assertEquals(fingerForCode("Digit6", "mozey"), "RI");
  assertEquals(fingerForCode("KeyY", "mozey"), "RI");
  assertEquals(fingerForCode("KeyH", "mozey"), "RI");
  // Right middle takes M from the right index; right ring takes 8.
  assertEquals(fingerForCode("KeyM", "mozey"), "RM");
  assertEquals(fingerForCode("Digit8", "mozey"), "RR");
});

Deno.test("fingerForCode: every ANSI key resolves under both methods", () => {
  for (const row of ANSI.rows) {
    for (const key of row) {
      for (const method of ["regular", "alternative", "mozey"] as const) {
        const finger = fingerForCode(key.code, method);
        if (!finger) {
          throw new Error(`no finger for ${key.code} under ${method}`);
        }
      }
    }
  }
});

Deno.test("zoneCodesForChar: q under alternative highlights the LP zone", () => {
  const zone = zoneCodesForChar("q", "alternative");
  if (!zone) throw new Error("zone is null");
  const set = new Set(zone);
  for (const code of ["KeyW", "Digit2", "KeyS", "KeyA"]) {
    if (!set.has(code)) throw new Error(`zone missing ${code}`);
  }
  if (set.has("KeyE")) throw new Error("zone should not contain KeyE");
});

Deno.test("zoneCodesForChar: j under regular highlights the RI zone", () => {
  const zone = zoneCodesForChar("j", "regular");
  if (!zone) throw new Error("zone is null");
  const set = new Set(zone);
  for (const code of ["KeyN", "KeyY"]) {
    if (!set.has(code)) throw new Error(`zone missing ${code}`);
  }
});

Deno.test("zoneCodesForChar: j under alternative highlights the RM zone", () => {
  const zone = zoneCodesForChar("j", "alternative");
  if (!zone) throw new Error("zone is null");
  const set = new Set(zone);
  for (const code of ["KeyY", "KeyU", "KeyH"]) {
    if (!set.has(code)) throw new Error(`zone missing ${code}`);
  }
  if (set.has("KeyN")) throw new Error("zone should not contain KeyN");
});

Deno.test("zoneCodesForChar: shifted A resolves through KeyA to the LP zone", () => {
  for (const method of ["regular", "alternative"] as const) {
    const zone = zoneCodesForChar("A", method);
    if (!zone) throw new Error(`zone is null under ${method}`);
    const set = new Set(zone);
    if (!set.has("KeyA")) throw new Error(`zone missing KeyA under ${method}`);
  }
});

Deno.test("fingerForChar: maps characters to their typing finger", () => {
  assertEquals(fingerForChar("d", "regular"), "LM");
  assertEquals(fingerForChar("j", "regular"), "RI");
});

Deno.test("fingerForChar: respects the method overrides", () => {
  assertEquals(fingerForChar("j", "alternative"), "RM");
  assertEquals(fingerForChar("j", "mozey"), "RM");
});

Deno.test("fingerForChar: space maps to the right thumb", () => {
  assertEquals(fingerForChar(" ", "regular"), "RT");
});

Deno.test("fingersForChar: space maps to both thumbs", () => {
  assertEquals(fingersForChar(" ", "regular"), ["LT", "RT"]);
});

Deno.test("fingersForChar: non-thumb chars map to a single finger", () => {
  assertEquals(fingersForChar("d", "regular"), ["LM"]);
  assertEquals(fingersForChar("j", "mozey"), ["RM"]);
});

Deno.test("fingersForChar: unmappable char returns null", () => {
  assertEquals(fingersForChar("é", "regular"), null);
  assertEquals(fingersForChar("", "regular"), null);
});

Deno.test("fingerLabelForChar: space reads as thumbs", () => {
  assertEquals(fingerLabelForChar(" ", "regular"), "Thumbs");
});

Deno.test("fingerLabelForChar: non-thumb chars use the finger name", () => {
  assertEquals(fingerLabelForChar("d", "regular"), "Left middle");
});

Deno.test("fingerLabelForChar: unmappable char returns null", () => {
  assertEquals(fingerLabelForChar("", "regular"), null);
});

Deno.test("zoneCodesForChar: space highlights both thumbs' keys", () => {
  const zone = zoneCodesForChar(" ", "regular");
  if (!zone) throw new Error("zone is null");
  const set = new Set(zone);
  for (const code of ["AltLeft", "Space", "AltRight"]) {
    if (!set.has(code)) throw new Error(`zone missing ${code}`);
  }
});

Deno.test("fingerForChar: shifted char resolves via its letter key", () => {
  assertEquals(fingerForChar("A", "regular"), "LP");
});

Deno.test("fingerForChar: unmappable or empty char returns null", () => {
  assertEquals(fingerForChar("é", "regular"), null);
  assertEquals(fingerForChar("", "regular"), null);
});

Deno.test("zoneCodesForChar: unmappable char returns null", () => {
  assertEquals(zoneCodesForChar("é", "regular"), null);
  assertEquals(zoneCodesForChar("\t", "alternative"), null);
});
