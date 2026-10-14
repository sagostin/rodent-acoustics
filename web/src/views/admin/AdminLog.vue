<script setup lang="ts">
// Build log admin: drafts + published posts (LOG/### auto-numbers).
// Publishing sets publishedAt; drafts stay hidden from the public /log feed.
import { onMounted, reactive, ref } from "vue";
import {
  adminCreateLogPost, adminDeleteLogPost, adminListLogPosts, adminUpdateLogPost,
  type ApiLogPost,
} from "../../lib/api";

const posts = ref<ApiLogPost[]>([]);
const state = ref<"loading" | "ready" | "error">("loading");
const note = ref("");
const editing = ref<string>(""); // slug currently open in the editor

async function load() {
  state.value = "loading";
  try {
    posts.value = await adminListLogPosts();
    state.value = "ready";
  } catch {
    state.value = "error";
  }
}

// ---- create ----
const add = reactive({ slug: "", title: "", summary: "", body: "", publish: false });
const adding = ref(false);

async function addPost() {
  if (adding.value) return;
  adding.value = true;
  note.value = "";
  try {
    const p = await adminCreateLogPost({ ...add, slug: add.slug.trim(), title: add.title.trim() });
    posts.value = [...posts.value, p].sort((a, b) => a.number.localeCompare(b.number));
    note.value = `${p.number} created${p.publishedAt ? " and published" : " as a draft"}.`;
    add.slug = "";
    add.title = "";
    add.summary = "";
    add.body = "";
    add.publish = false;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "create failed";
  } finally {
    adding.value = false;
  }
}

// ---- edit ----
const draft = reactive({ title: "", summary: "", body: "" });

function openEditor(p: ApiLogPost) {
  editing.value = p.slug;
  draft.title = p.title;
  draft.summary = p.summary;
  draft.body = p.body;
}

async function savePost(p: ApiLogPost) {
  note.value = "";
  try {
    const updated = await adminUpdateLogPost(p.slug, { ...draft });
    Object.assign(p, updated);
    editing.value = "";
    note.value = `${p.number} saved.`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "save failed";
  }
}

async function togglePublish(p: ApiLogPost) {
  note.value = "";
  try {
    const updated = await adminUpdateLogPost(p.slug, { publish: !p.publishedAt });
    Object.assign(p, updated);
    note.value = `${p.number} ${p.publishedAt ? "published" : "unpublished"}.`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "update failed";
  }
}

async function removePost(p: ApiLogPost) {
  if (!confirm(`Delete ${p.number} "${p.title}"?`)) return;
  note.value = "";
  try {
    await adminDeleteLogPost(p.slug);
    posts.value = posts.value.filter((x) => x.slug !== p.slug);
    note.value = `${p.number} deleted.`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "delete failed";
  }
}

const published = (iso: string | null) =>
  iso ? new Date(iso).toLocaleDateString("en-CA", { month: "short", day: "numeric", year: "numeric" }) : null;

onMounted(load);
</script>

<template>
  <section>
    <h1 style="margin: 0 0 20px; font-size: 20px; font-weight: 600; color: #e6e8eb">Build log</h1>
    <p v-if="state === 'loading'" style="color: #9a9ea6">Loading…</p>
    <p v-else-if="state === 'error'" class="adm-note">Couldn't reach the API.</p>
    <template v-else>
      <table class="adm-table">
        <thead>
          <tr><th>№</th><th>Slug</th><th>Title</th><th>Status</th><th>Actions</th></tr>
        </thead>
        <tbody>
          <template v-for="p in posts" :key="p.slug">
            <tr>
              <td style="white-space: nowrap; color: #f2c230">{{ p.number }}</td>
              <td style="color: #9a9ea6">{{ p.slug }}</td>
              <td style="color: #e6e8eb">{{ p.title }}</td>
              <td>
                <span class="adm-status" :class="{ 'is-hot': p.publishedAt }">
                  {{ p.publishedAt ? `Published ${published(p.publishedAt)}` : "Draft" }}
                </span>
              </td>
              <td style="white-space: nowrap">
                <button type="button" class="adm-btn adm-btn-ghost" style="padding: 6px 10px; font-size: 12px" @click="openEditor(p)">Edit</button>
                <button type="button" class="adm-btn adm-btn-ghost" style="padding: 6px 10px; font-size: 12px; margin-left: 6px" @click="togglePublish(p)">
                  {{ p.publishedAt ? "Unpublish" : "Publish" }}
                </button>
                <button type="button" class="adm-btn adm-btn-danger" style="padding: 6px 10px; font-size: 12px; margin-left: 6px" @click="removePost(p)">Delete</button>
              </td>
            </tr>
            <tr v-if="editing === p.slug">
              <td colspan="5" style="background: #18191d">
                <form style="display: flex; flex-direction: column; gap: 12px; padding: 8px 0" @submit.prevent="savePost(p)">
                  <label class="adm-label">Title<input v-model="draft.title" required class="adm-input" /></label>
                  <label class="adm-label">Summary<input v-model="draft.summary" class="adm-input" /></label>
                  <label class="adm-label">Body<textarea v-model="draft.body" rows="8" class="adm-input" style="resize: vertical" /></label>
                  <div style="display: flex; gap: 10px">
                    <button class="adm-btn" type="submit">Save</button>
                    <button type="button" class="adm-btn adm-btn-ghost" @click="editing = ''">Cancel</button>
                  </div>
                </form>
              </td>
            </tr>
          </template>
          <tr v-if="posts.length === 0">
            <td colspan="5" style="color: #9a9ea6">No log posts yet.</td>
          </tr>
        </tbody>
      </table>

      <div class="adm-card" style="margin-top: 28px">
        <h2 style="margin: 0 0 14px; font-size: 14px; letter-spacing: 1px; text-transform: uppercase; color: #f2c230">New post</h2>
        <form style="display: flex; flex-direction: column; gap: 12px" @submit.prevent="addPost">
          <div style="display: flex; gap: 14px; flex-wrap: wrap">
            <label class="adm-label" style="flex: 1 1 200px">Slug<input v-model="add.slug" required class="adm-input" placeholder="first-rip" /></label>
            <label class="adm-label" style="flex: 2 1 280px">Title<input v-model="add.title" required class="adm-input" /></label>
          </div>
          <label class="adm-label">Summary<input v-model="add.summary" class="adm-input" /></label>
          <label class="adm-label">Body<textarea v-model="add.body" rows="6" class="adm-input" style="resize: vertical" /></label>
          <div style="display: flex; gap: 14px; align-items: center">
            <button class="adm-btn" type="submit" :disabled="adding">{{ adding ? "Saving…" : "Create" }}</button>
            <label class="adm-label" style="flex-direction: row; align-items: center; gap: 8px">
              <input v-model="add.publish" type="checkbox" style="width: 18px; height: 18px; accent-color: #f2c230" /> Publish immediately
            </label>
          </div>
        </form>
      </div>
      <p aria-live="polite" class="adm-note" style="margin-top: 16px">{{ note }}</p>
    </template>
  </section>
</template>
