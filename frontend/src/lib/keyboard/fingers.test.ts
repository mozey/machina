import { ANSI } from "./layout.ts";
import { fingerForCode, zoneCodesForChar } from "./fingers.ts";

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

Deno.test("fingerForCode: every ANSI key resolves under both methods", () => {
  for (const row of ANSI.rows) {
    for (const key of row) {
      for (const method of ["regular", "alternative"] as const) {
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

Deno.test("zoneCodesForChar: unmappable char returns null", () => {
  assertEquals(zoneCodesForChar("é", "regular"), null);
  assertEquals(zoneCodesForChar("\t", "alternative"), null);
});
