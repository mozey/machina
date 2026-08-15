<script lang="ts">
  import { onMount } from "svelte";
  import { AppService } from "../bindings/machina";

  let schemaVersion = $state("loading…");

  onMount(async () => {
    try {
      schemaVersion = await AppService.SchemaVersion();
    } catch (err) {
      schemaVersion = `error: ${String(err)}`;
    }
  });
</script>

<main class="flex min-h-screen flex-col items-center justify-center gap-8 bg-base-300 p-8">
  <h1 class="text-4xl font-bold">machina</h1>

  <div class="card w-96 bg-base-100 shadow-xl">
    <div class="card-body items-center text-center">
      <h2 class="card-title">Backend</h2>
      <p>SQLite schema version:</p>
      <p class="badge badge-primary badge-lg">{schemaVersion}</p>
      <div class="card-actions">
        <button class="btn btn-primary">btn-primary</button>
      </div>
    </div>
  </div>
</main>
