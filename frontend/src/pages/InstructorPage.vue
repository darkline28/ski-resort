
<script setup lang="ts">
import { lessonActions } from '@/bookingRules';
import { useCurrentTime } from '@/useCurrentTime';
import { computed, ref, watch } from 'vue';
import { instructorApi } from '@/api';
import { resortApi, type Calendar } from '@/api/resort';
import InstructorTimeOff from '@/components/InstructorTimeOff.vue';
import type { Booking } from '@/types';
const now = useCurrentTime();

const bookings = ref<Booking[]>([]);
const calendar = ref<Calendar>();
const actionError = ref('');
const error = ref('');
const loading = ref(false);
const updating = ref(false);

function localDateString(date: Date): string {
  return new Intl.DateTimeFormat('sv-SE', {timeZone:'Europe/Moscow', year:'numeric', month:'2-digit', day:'2-digit'}).format(date);
}

const today = computed(() => localDateString(new Date(now.value)));
const selectedDate = ref(today.value);
const visibleMonth = ref(today.value.slice(0, 7));
const weekdays = ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс'];
const monthFormat = new Intl.DateTimeFormat('ru-RU', { month: 'long', year: 'numeric', timeZone: 'UTC' });
const dayFormat = new Intl.DateTimeFormat('ru-RU', { dateStyle: 'full', timeZone: 'UTC' });
const monthStart = computed(() => new Date(visibleMonth.value + '-01T00:00:00Z'));
const monthTitle = computed(() => monthFormat.format(monthStart.value));
const selectedDayTitle = computed(() => dayFormat.format(new Date(selectedDate.value + 'T00:00:00Z')));
const monthDays = computed(() => {
  const first = monthStart.value;
  const leading = (first.getUTCDay() + 6) % 7;
  const count = new Date(Date.UTC(first.getUTCFullYear(), first.getUTCMonth() + 1, 0)).getUTCDate();
  return Array.from({ length: leading + count }, (_, index) => {
    const number = index - leading + 1;
    return number > 0
      ? { number, date: visibleMonth.value + '-' + String(number).padStart(2, '0') }
      : null;
  });
});

function changeMonth(offset: number) {
  const date = new Date(monthStart.value);
  date.setUTCMonth(date.getUTCMonth() + offset);
  visibleMonth.value = date.toISOString().slice(0, 7);
}

const statusLabels: Record<string, string> = {
  confirmed: 'Подтверждено',
  cancelled: 'Отменено',
  completed: 'Завершено',
  no_show: 'Неявка',
};

function statusLabel(status: string): string {
  return statusLabels[status] ?? status;
}

function formatTime(value: string): string {
  const date = new Date(value);

  if (Number.isNaN(date.getTime())) {
    return 'Время не указано';
  }

  return date.toLocaleTimeString('ru-RU', {
    timeZone: 'Europe/Moscow',
    hour: '2-digit',
    minute: '2-digit',
  });
}

let loadVersion = 0;
async function load() {
  const version = ++loadVersion;
  loading.value = true;
  error.value = '';
  bookings.value = [];

  try {
    const result = await resortApi.calendar(selectedDate.value);
    if (version !== loadVersion) return;
    calendar.value = result;
    bookings.value = (result.bookings ?? []).map(item => ({
      id: item.id, type: 'lesson' as const, title: item.service_name, clientName: item.client_name,
      start: item.starts_at, end: item.ends_at, status: item.status as Booking['status'],
    })).sort((a, b) => Date.parse(a.start) - Date.parse(b.start));
  } catch (e) {
    if (version === loadVersion) error.value = (e as Error).message;
  } finally {
    if (version === loadVersion) loading.value = false;
  }
}

function selectToday() {
  visibleMonth.value = today.value.slice(0, 7);
  selectedDate.value = today.value;
}
async function setStatus(booking: Booking, status: 'completed' | 'no_show') {
  if (updating.value || booking.status !== 'confirmed' || !lessonActions(booking.start, booking.end).includes(status)) return;
  if (!confirm('Изменить статус занятия?')) return;
  updating.value = true;
  actionError.value = '';
  try {
    await instructorApi.setStatus(booking.id, status);
    await load();
  } catch (e) {
    await load();
    actionError.value = e instanceof Error ? e.message : 'Не удалось изменить статус';
  } finally { updating.value = false; }
}

watch(selectedDate, () => {
  calendar.value = undefined;
  actionError.value = '';
  void load();
}, { immediate: true });
</script>

<template>
  <div class="container section section--top">
    <h1 class="h1">Кабинет инструктора</h1>
    <RouterLink class="btn btn--outline btn--sm" to="/profile">Настройки профиля</RouterLink>

    <p class="lead">
      Просматривайте свои занятия и расписание на выбранную дату.
    </p>

    <div class="card panel">
      <h2 class="h3">Мои занятия</h2>

      <section class="instructor-calendar" aria-label="Календарь занятий">
        <div class="calendar-controls">
          <button type="button" class="btn btn--outline btn--sm" aria-label="Предыдущий месяц" @click="changeMonth(-1)">‹</button>
          <h3 aria-live="polite">{{ monthTitle }}</h3>
          <button type="button" class="btn btn--outline btn--sm" aria-label="Следующий месяц" @click="changeMonth(1)">›</button>
        </div>
        <div class="calendar-days">
          <span v-for="weekday in weekdays" :key="weekday" class="calendar-weekday">{{ weekday }}</span>
          <template v-for="(day, index) in monthDays" :key="day?.date ?? index">
            <button
              v-if="day"
              type="button"
              class="calendar-day"
              :aria-label="dayFormat.format(new Date(day.date + 'T00:00:00Z'))"
              :aria-pressed="selectedDate === day.date"
              :aria-current="today === day.date ? 'date' : undefined"
              @click="selectedDate = day.date"
            >{{ day.number }}</button>
            <span v-else aria-hidden="true"></span>
          </template>
        </div>
        <button type="button" class="btn btn--outline btn--sm" @click="selectToday">Сегодня</button>
      </section>

      <h3 class="h3" aria-live="polite">{{ selectedDayTitle }} · МСК</h3>
      <p v-if="actionError" class="state-error" role="alert">{{ actionError }}</p>
      <div v-if="calendar && !loading && !error" class="form-stack">
        <p><b>Рабочее время</b> · {{ (calendar.schedules ?? []).map(slot => formatTime(slot.starts_at) + ' — ' + formatTime(slot.ends_at)).join(', ') || 'Нет смен' }}</p>
        <p><b>Свободное время</b> · {{ (calendar.free ?? []).map(slot => formatTime(slot.starts_at) + ' — ' + formatTime(slot.ends_at)).join(', ') || 'Нет свободного времени' }}</p>
      </div>
      <InstructorTimeOff v-if="calendar" v-show="!loading && !error" :date="selectedDate"
        :schedules="calendar.schedules ?? []" :blocks="calendar.time_off ?? []" @changed="load" />
      <p v-if="loading" class="muted">
        Загружаем занятия...
      </p>

      <template v-else-if="error">
        <p class="state-error">{{ error }}</p>

        <button
          type="button"
          class="btn btn--outline btn--sm"
          @click="load"
        >
          Повторить
        </button>
      </template>

      <p v-else-if="!bookings.length" class="muted">
        На выбранную дату занятий нет.
      </p>

      <div
        v-for="booking in !loading && !error ? bookings : []"
        :key="booking.id"
        class="booking-line"
      >
        <div>
          <b>{{ booking.title }}</b>

          <p class="muted">
            Клиент: {{ booking.clientName || 'Не указан' }}
          </p>

          <p class="muted">
            {{ formatTime(booking.start) }} —
            {{ formatTime(booking.end) }}
            · {{ statusLabel(booking.status) }}
          </p>
        </div>

        <div v-if="booking.status === 'confirmed' && lessonActions(booking.start, booking.end, now).includes('no_show')">
        <button
          type="button"
          class="btn btn--primary btn--sm"
          :disabled="updating"
          @click="setStatus(booking, 'completed')"
          v-if="lessonActions(booking.start, booking.end, now).includes('completed')"
        >
          Завершить
        </button>
        <button type="button" class="btn btn--outline btn--sm" :disabled="updating" @click="setStatus(booking, 'no_show')">Неявка</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.instructor-calendar {
  max-width: 430px;
  margin: 0 0 24px;
}

.calendar-controls {
  display: grid;
  grid-template-columns: auto 1fr auto;
  align-items: center;
  gap: 8px;
  text-align: center;
}

.calendar-controls h3 {
  margin: 0;
  font-size: 1rem;
}

.calendar-days {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  gap: 4px;
  margin: 12px 0;
}

.calendar-weekday {
  text-align: center;
  font-size: .85rem;
}

.calendar-day {
  min-height: 40px;
  padding: 2px;
  border: 1px solid #dce6f2;
  border-radius: 8px;
  background: #fff;
  color: #183657;
  font: inherit;
  cursor: pointer;
}

.calendar-day:hover {
  background: #e8f0f9;
}

.calendar-day[aria-current='date'] {
  border-color: #1c3a61;
}

.calendar-day[aria-pressed='true'] {
  background: #1c3a61;
  color: #fff;
}

.calendar-day:focus-visible {
  outline: 3px solid #8fb6e5;
  outline-offset: 1px;
}
</style>
