Deno.test("scaffold smoke test", () => {
  if (1 + 1 !== 2) {
    throw new Error("unreachable");
  }
});
