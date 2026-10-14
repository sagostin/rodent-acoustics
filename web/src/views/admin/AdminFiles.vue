<script setup lang="ts">
// Files — upload, list, delete. Each upload returns a key + URL; the URL
// is what the admin pastes into SiteContent fields like kit.zipUrl or
// terms.agreementPdfUrl. The agreement PDF ships embedded and is
// pre-seeded on first boot, so /terms "Agreement PDF" works immediately.
import { onMounted, ref } from "vue";
import { adminDeleteFile, adminListFiles, adminUploadFile, type ApiUpload } from "../../lib/api";

const files = ref<ApiUpload[]>([]);
const state = ref<"loading" | "ready" | "error">("loading");
const note = ref("");
const uploading = ref(false);

async function load() {
  state.value = "loading";
  try {
    files.value = await adminListFiles();
    state.value = "ready";
  } catch {
    state.value = "error";
  }
}

async function onPick(e: Event) {
  const input = e.target as HTMLInputElement;
  const f = input.files?.[0];
  if (!f) return;
  uploading.value = true;
  note.value = "";
  try {
    const up = await adminUploadFile(f);
    files.value = [up, ...files.value];
    note.value = `Uploaded ${up.filename} (${formatBytes(up.size)}) → ${up.url}`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "upload failed";
  } finally {
    uploading.value = false;
    input.value = "";
  }
}

async function remove(f: ApiUpload) {
  if (!confirm(`Delete ${f.filename}? Anything linking to ${f.url} will break.`)) return;
  note.value = "";
  try {
    await adminDeleteFile(f.key);
    files.value = files.value.filter((x) => x.key !== f.key);
    note.value = `Deleted ${f.filename}.`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "delete failed";
  }
}

async function copy(url: string) {
  try {
    await navigator.clipboard.writeText(url);
    note.value = `Copied ${url} to clipboard.`;
  } catch {
    note.value = `Copy failed — the URL is ${url}.`;
  }
}

function formatBytes(n: number): string {
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
  return `${(n / 1024 / 1024).toFixed(2)} MB`;
}

onMounted(load);
</script>

<template>
  <section>
    <h1 style="margin: 0 0 20px; font-size: 20px; font-weight: 600; color: #e6e8eb">Files</h1>
    <p style="margin: 0 0 14px; font-size: 13px; color: #9a9ea6; max-width: 56rem">
      Uploaded files live under <code>uploads/</code> and are served at <code>/api/v1/files/{key}</code>. Paste the URL into a SiteContent field (e.g. <code>kit.zipUrl</code>, <code>terms.agreementPdfUrl</code>, <code>kit.svgShortDarkUrl</code>) and the public site's button/link activates.
    </p>

    <div class="adm-card" style="margin-bottom: 20px">
      <label class="adm-label" style="flex: none">
        Upload a file (max 25 MB)
        <input
          type="file"
          :disabled="uploading"
          @change="onPick"
          style="margin-top: 6px; color: #e6e8eb; font-family: inherit; font-size: 14px"
        />
      </label>
      <p v-if="uploading" style="margin: 8px 0 0; color: #9a9ea6; font-size: 13px">Uploading…</p>
    </div>

    <p v-if="state === 'loading'" style="color: #9a9ea6">Loading…</p>
    <p v-else-if="state === 'error'" class="adm-note">Couldn't reach the API.</p>
    <template v-else>
      <div v-if="files.length === 0" style="border: 1px dashed #3a3d44; padding: 28px; color: #7c808a; font-size: 14px">
        No files uploaded yet. The agreement PDF is pre-seeded on first boot.
      </div>
      <div v-else style="overflow-x: auto">
        <table class="adm-table">
          <thead>
            <tr><th>Filename</th><th>Size</th><th>URL</th><th>Modified</th><th /></tr>
          </thead>
          <tbody>
            <tr v-for="f in files" :key="f.key">
              <td style="color: #f2c230">{{ f.filename }}</td>
              <td style="white-space: nowrap">{{ formatBytes(f.size) }}</td>
              <td style="font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12px; color: #9a9ea6">{{ f.url }}</td>
              <td style="white-space: nowrap; color: #9a9ea6; font-size: 12px">{{ f.modified }}</td>
              <td style="display: flex; gap: 6px; flex-wrap: nowrap; align-items: center; padding: 6px">
                <button type="button" class="adm-btn" style="padding: 6px 10px; font-size: 12px" @click="copy(f.url)">Copy URL</button>
                <button type="button" class="adm-btn adm-btn-danger" style="padding: 6px 10px; font-size: 12px" @click="remove(f)">Delete</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
    <p aria-live="polite" class="adm-note" style="margin-top: 16px">{{ note }}</p>
  </section>
</template>
