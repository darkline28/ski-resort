<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { adminApi } from '@/api';
import type { Booking } from '@/types';

const props = defineProps<{ unitId: number }>();
const bookings = ref<Booking[]>([]);
const loading = ref(false);
const error = ref('');
const filter = ref<'all' | 'issued' | 'returned'>('all');
const filters = [
  { id: 'all', label: 'Все аренды' },
  { id: 'issued', label: 'Выдачи' },
  { id: 'returned', label: 'Возвраты' },
] as const;
const visibleBookings = computed(() => bookings.value.filter(booking => {
  if (filter.value === 'issued') return Boolean(booking.issuedAt);
  if (filter.value === 'returned') return Boolean(booking.returnedAt);
  return true;
}));
let version = 0;

const statuses = {
  pending: 'Ожидает подтверждения', confirmed: 'Подтверждена', issued: 'Выдана',
  returned: 'Возвращена', cancelled: 'Отменена', completed: 'Завершена', no_show: 'Неявка',
};
const format = (value: string) => new Date(value).toLocaleString('ru-RU', { timeZone: 'Europe/Moscow' });

async function load() {
  const request = ++version;
  const unitId = props.unitId;
  loading.value = true;
  error.value = '';
  bookings.value = [];
  try {
    const result = await adminApi.bookings('rental');
    if (request === version) {
      bookings.value = result.filter(booking => booking.equipmentUnitIds?.includes(unitId))
        .sort((a, b) => Date.parse(b.start) - Date.parse(a.start));
    }
  } catch (e) {
    if (request === version) error.value = e instanceof Error ? e.message : 'Не удалось загрузить историю';
  } finally {
    if (request === version) loading.value = false;
  }
}

watch(() => props.unitId, () => {
  filter.value = 'all';
  void load();
}, { immediate: true });
</script>

<template>
  <section class="form-stack unit-history" aria-labelledby="unit-history-heading">
    <h3 id="unit-history-heading" class="h3">История экземпляра №{{ unitId }}</h3>
    <div class="history-actions">
      <button
        v-for="option in filters"
        :key="option.id"
        type="button"
        class="filter-pill"
        :class="{ 'filter-pill--active': filter === option.id }"
        :aria-pressed="filter === option.id"
        @click="filter = option.id"
      >{{ option.label }}</button>
      <button type="button" class="btn btn--outline btn--sm" :disabled="loading" @click="load">
        Обновить историю
      </button>
    </div>

    <p v-if="loading" role="status">Загружаем аренды…</p>
    <div v-else-if="error">
      <p class="state-error" role="alert">{{ error }}</p>
      <button type="button" class="btn btn--outline btn--sm" @click="load">Повторить</button>
    </div>
    <p v-else-if="!bookings.length">Экземпляр пока не бронировали.</p>
    <p v-else-if="!visibleBookings.length" role="status">Для этого экземпляра нет записей с выбранным событием.</p>
    <ul v-else class="history-list">
      <li v-for="booking in visibleBookings" :key="booking.id" class="booking-line">
        <div>
          <b>Бронь №{{ booking.id }} · {{ statuses[booking.status] }}</b>
          <p v-if="booking.clientName">Клиент: {{ booking.clientName }}</p>
          <dl class="history-dates">
            <dt>Плановая аренда</dt>
            <dd>{{ format(booking.start) }} — {{ format(booking.end) }} (МСК)</dd>
            <dt>Фактическая выдача</dt>
            <dd>{{ booking.issuedAt ? format(booking.issuedAt) + ' (МСК)' : 'Время не указано' }}</dd>
            <dt>Фактический возврат</dt>
            <dd>{{ booking.returnedAt ? format(booking.returnedAt) + ' (МСК)' : 'Время не указано' }}</dd>
          </dl>
        </div>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.unit-history {
  margin-top: 24px;
}

.history-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.history-list {
  list-style: none;
  padding: 0;
  margin: 0;
}

.history-dates dt {
  font-weight: 600;
}

.history-dates dd {
  margin: 0 0 8px;
}
</style>
