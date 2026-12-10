<script setup lang="ts">
import { ref, watch, computed } from 'vue';
import { bookingApi } from '@/api';
import { ApiError } from '@/api/client';
import { auth } from '@/stores/auth';
import { canCancelBooking } from '@/bookingRules';
import { useCurrentTime } from '@/useCurrentTime';
import type { Booking } from '@/types';

type AccountBooking = Booking & {
  bookingType: 'lesson' | 'rental';
};

const bookings = ref<AccountBooking[]>([]);
const error = ref('');
const actionError = ref('');
const loading = ref(true);
const cancellingId = ref<string | null>(null);

const view = ref<'upcoming' | 'active' | 'history' | 'waiting'>('upcoming');
const offset = ref(0);
const legacyList = ref(false);
const pageSize = 20;
const currentTime = useCurrentTime();
const visibleBookings = computed(() => {
  if (view.value !== 'waiting') return bookings.value;
  const now = currentTime.value;
  return bookings.value.filter(booking => booking.type === 'rental' &&
    ['confirmed', 'pending'].includes(booking.status) &&
    Date.parse(booking.start) <= now && Date.parse(booking.end) > now);
});
const hasBookings = computed(() => visibleBookings.value.length > 0);

function statusLabel(status: string): string {
  const labels: Record<string, string> = {
    pending: 'Ожидает подтверждения',
    confirmed: 'Подтверждено',
    cancelled: 'Отменено',
    completed: 'Завершено',
    no_show: 'Неявка',
    issued: 'Выдано',
    returned: 'Возвращено',
  };

  return labels[status] ?? status;
}

function formatDate(value: string): string {
  const date = new Date(value);

  if (Number.isNaN(date.getTime())) {
    return 'Дата не указана';
  }

  return date.toLocaleString('ru-RU', {
    timeZone: 'Europe/Moscow',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

function formatPrice(value?: number): string {
  if (value == null) return '—';

  return `${value.toLocaleString('ru-RU')} ₽`;
}

function bookingKey(booking: AccountBooking): string {
  return `${booking.bookingType}-${booking.id}`;
}

function canCancel(booking: AccountBooking): boolean {
  return canCancelBooking(booking.bookingType,booking.status,booking.start,currentTime.value);
}

let loadVersion = 0;
async function load() {
  const version = ++loadVersion;
  const selectedView = view.value;
  loading.value = true;
  error.value = '';

  try {
    if (selectedView !== 'waiting' && !legacyList.value) {
      try {
        const result = await bookingApi.timeline(selectedView, pageSize, offset.value);
        if (version === loadVersion) bookings.value = result;
        return;
      } catch (e) {
        if (!(e instanceof ApiError) || ![404, 405].includes(e.status)) throw e;
        if (version !== loadVersion) return;
        legacyList.value = true;
      }
    }
    const result = await bookingApi.my();
    if (version !== loadVersion) return;
    error.value = (selectedView === 'waiting' ? result.errors.filter(message => message.includes('аренду')) : result.errors).join('. ');
    const now = Date.now();
    bookings.value = selectedView === 'waiting' ? result.bookings : result.bookings.filter(booking => {
      const planned = ['confirmed', 'pending'].includes(booking.status);
      const start = Date.parse(booking.start);
      const end = Date.parse(booking.end);
      if (selectedView === 'upcoming') return planned && start > now;
      if (selectedView === 'active') return booking.status === 'issued' ||
        (booking.type === 'lesson' && booking.status === 'confirmed' && start <= now && end > now);
      return ['cancelled', 'returned', 'completed', 'no_show'].includes(booking.status) || (planned && end <= now);
    });
  } catch (e) {
    if (version !== loadVersion) return;
    error.value = e instanceof Error ? e.message : 'Не удалось загрузить бронирования.';
    bookings.value = [];
  } finally {
    if (version === loadVersion) loading.value = false;
  }
}

async function cancel(booking: AccountBooking) {
  if (cancellingId.value || loading.value || !canCancel(booking)) return;
  if (!confirm('Отменить бронирование?')) return;

  actionError.value = '';
  cancellingId.value = bookingKey(booking);

  try {
    await bookingApi.cancel(booking.id, booking.bookingType);
    await load();
  } catch (e) {
    actionError.value = e instanceof ApiError && e.status === 409
      ? e.message
      : 'Не удалось отменить бронирование. Проверьте состояние записи перед повтором.';
    await load();
  } finally {
    cancellingId.value = null;
  }
}

function selectView(next: typeof view.value) {
  offset.value = 0;
  view.value = next;
}

watch([view, offset], load, { immediate: true });
</script>

<template>
  <div class="container section section--top">
    <h1 class="h1">Личный кабинет</h1>
    <RouterLink class="btn btn--outline btn--sm" to="/profile">Настройки профиля</RouterLink>

    <p class="lead">
      Здравствуйте, {{ auth.user?.name }}! Здесь ваши бронирования.
    </p>

    <div class="card panel">
      <h2 class="h3">Мои записи</h2>
      <div class="filters" aria-label="Список бронирований">
        <button type="button" class="filter-pill" :aria-pressed="view === 'upcoming'" @click="selectView('upcoming')">Предстоящие</button>
        <button type="button" class="filter-pill" :aria-pressed="view === 'active'" @click="selectView('active')">Активные</button>
        <button type="button" class="filter-pill" :aria-pressed="view === 'waiting'" @click="selectView('waiting')">Ожидают выдачи</button>
        <button type="button" class="filter-pill" :aria-pressed="view === 'history'" @click="selectView('history')">История</button>
      </div>

      <p v-if="loading">Загрузка...</p>
      <p v-if="actionError" class="state-error">{{ actionError }}</p>

      <template v-if="!loading && error && !hasBookings">
        <p class="state-error">{{ error }}</p>

        <button
          type="button"
          class="btn btn--outline btn--sm"
          @click="load"
        >
          Попробовать снова
        </button>
      </template>

      <p v-else-if="!loading && !hasBookings">
        Записей пока нет.
      </p>

      <template v-else-if="!loading">
        <p v-if="error" class="state-error">{{ error }} <button type="button" class="btn btn--outline btn--sm" @click="load">Повторить</button></p>

        <div
          v-for="booking in visibleBookings"
          :key="bookingKey(booking)"
          class="booking-line"
        >
          <div>
            <b>{{ booking.title }}</b>

            <p class="muted">
              {{
                booking.bookingType === 'lesson'
                  ? 'Занятие'
                  : 'Аренда оборудования'
              }}
              · {{ formatDate(booking.start) }}
              — {{ formatDate(booking.end) }} (МСК)
              · {{ statusLabel(booking.status) }}
              · {{ formatPrice(booking.total) }}
            </p>
            <p v-if="booking.issuedAt">Выдача {{ formatDate(booking.issuedAt) }} (МСК)</p>
            <p v-if="booking.returnedAt">Возврат {{ formatDate(booking.returnedAt) }} (МСК)</p>
          </div>

          <button
            v-if="canCancel(booking)"
            type="button"
            class="btn btn--outline btn--sm"
            :disabled="cancellingId !== null"
            @click="cancel(booking)"
          >
            {{
              cancellingId === bookingKey(booking)
                ? 'Отменяем...'
                : 'Отменить'
            }}
          </button>
        </div>
      </template>
      <div v-if="!legacyList && view !== 'waiting' && (offset > 0 || (!error && bookings.length === pageSize))" class="filters">
        <button type="button" class="btn btn--outline btn--sm" :disabled="loading || offset === 0" @click="offset -= pageSize">Назад</button>
        <button type="button" class="btn btn--outline btn--sm" :disabled="loading || !!error || bookings.length < pageSize" @click="offset += pageSize">Дальше</button>
      </div>
    </div>
  </div>
</template>
