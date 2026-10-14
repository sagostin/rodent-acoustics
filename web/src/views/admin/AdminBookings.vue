<script setup lang="ts">
// Bookings inbox — newest first, status triage (new → replied/booked/declined).
import { onMounted, ref } from "vue";
import { adminListBookings, adminSetBookingStatus, type ApiBooking } from "../../lib/api";

const bookings = ref<ApiBooking[]>([]);
const state = ref<"loading" | "ready" | "error">("loading");
const note = ref("");

async function load() {
  state.value = "loading";
  try {
    bookings.value = await adminListBookings();
    state.value = "ready";
  } catch {
    state.value = "error";
  }
}

async function setStatus(b: ApiBooking, status: ApiBooking["status"]) {
  note.value = "";
  try {
    const updated = await adminSetBookingStatus(b.id, status);
    Object.assign(b, updated);
  } catch (e) {
    note.value = e instanceof Error ? e.message : "update failed";
  }
}

const statuses: ApiBooking["status"][] = ["new", "replied", "booked", "declined"];
const submitted = (iso: string) => new Date(iso).toLocaleDateString("en-CA", { month: "short", day: "numeric", year: "numeric" });

onMounted(load);
</script>

<template>
  <section>
    <h1 style="margin: 0 0 20px; font-size: 20px; font-weight: 600; color: #e6e8eb">Bookings inbox</h1>
    <p v-if="state === 'loading'" style="color: #9a9ea6">Loading…</p>
    <p v-else-if="state === 'error'" class="adm-note">Couldn't reach the API.</p>
    <p v-else-if="bookings.length === 0" style="color: #9a9ea6">No booking requests yet.</p>
    <template v-else>
      <div style="overflow-x: auto">
        <table class="adm-table">
          <thead>
            <tr><th>Submitted</th><th>Crew / event</th><th>Date</th><th>Crowd</th><th>Power</th><th>Message</th><th>Status</th></tr>
          </thead>
          <tbody>
            <tr v-for="b in bookings" :key="b.id">
              <td style="white-space: nowrap; color: #9a9ea6">{{ submitted(b.createdAt) }}</td>
              <td style="color: #e6e8eb">{{ b.crew }}</td>
              <td style="white-space: nowrap">{{ b.date }}</td>
              <td>{{ b.crowd }}</td>
              <td>{{ b.power }}</td>
              <td style="max-width: 320px; white-space: pre-wrap; color: #9a9ea6">{{ b.message }}</td>
              <td>
                <select
                  class="adm-input" style="width: auto; padding: 6px 8px; font-size: 12px"
                  :value="b.status" aria-label="Booking status"
                  @change="setStatus(b, ($event.target as HTMLSelectElement).value as ApiBooking['status'])"
                >
                  <option v-for="s in statuses" :key="s" :value="s">{{ s }}</option>
                </select>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p aria-live="polite" class="adm-note">{{ note }}</p>
    </template>
  </section>
</template>
