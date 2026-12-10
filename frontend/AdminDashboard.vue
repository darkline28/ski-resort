<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { request } from '@/api/client';

const metrics = {
  clients: 'Клиенты',
  active_instructors: 'Активные инструкторы',
  upcoming_lessons: 'Предстоящие занятия',
  current_lessons: 'Занятия сейчас',
  active_rentals: 'Выданные аренды',
  overdue_rentals: 'Просроченные аренды',
  conflicting_bookings: 'Брони с конфликтами',
  total_units: 'Всего экземпляров',
  available_units: 'Доступные экземпляры',
  issued_units: 'Выданные экземпляры',
  maintenance_units: 'На техобслуживании',
};
type Dashboard = Record<keyof typeof metrics, number>;
const data = ref<Dashboard | null>(null);
const loading = ref(false);
const error = ref('');

async function load() {
  if (loading.value) return;
  loading.value = true;
  error.value = '';
  try {
    data.value = await request<Dashboard>('/admin/dashboard');
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Не удалось загрузить статистику.';
  } finally {
    loading.value = false;
  }
}
onMounted(load);
</script>

<template>
  <section class="form-stack">
    <h2 class="h3">Статистика курорта</h2>
    <p v-if="loading" role="status">Загружаем статистику…</p>
    <p v-if="error" role="alert" class="state-error">{{ error }}</p>
    <dl v-if="data">
      <div v-for="(label, name) in metrics" :key="name" class="booking-line">
        <dt>{{ label }}</dt>
        <dd>{{ data[name]?.toLocaleString('ru-RU') ?? '—' }}</dd>
      </div>
    </dl>
    <button class="btn btn--outline btn--sm" type="button" :disabled="loading" @click="load">
      {{ error ? 'Повторить' : 'Обновить' }}
    </button>
  </section>
</template>
