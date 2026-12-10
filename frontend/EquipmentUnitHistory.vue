<script setup lang="ts">
import { ref, watch } from 'vue';
import { adminApi } from '@/api';
import type { Booking } from '@/types';

const props = defineProps<{ unitId: number }>();
const bookings = ref<Booking[]>([]);
const loading = ref(false);
const error = ref('');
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

watch(() => props.unitId, load, { immediate: true });
</script>

<template>
  <section class="form-stack">
    <h3 class="h3">История экземпляра</h3>
    <p v-if="loading" role="status">Загружаем аренды…</p>
    <div v-else-if="error">
      <p class="state-error" role="alert">{{ error }}</p>
      <button type="button" class="btn btn--outline btn--sm" @click="load">Повторить</button>
    </div>
    <p v-else-if="!bookings.length">Экземпляр пока не бронировали.</p>
    <ul v-else>
      <li v-for="booking in bookings" :key="booking.id">
        <b>Бронь №{{ booking.id }} · {{ statuses[booking.status] }}</b>
        <p>{{ format(booking.start) }} — {{ format(booking.end) }} (МСК)</p>
        <p v-if="booking.issuedAt">Выдача {{ format(booking.issuedAt) }}</p>
        <p v-if="booking.returnedAt">Возврат {{ format(booking.returnedAt) }}</p>
      </li>
    </ul>
  </section>
</template>
