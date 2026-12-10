<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { adminApi } from '@/api';

const metrics = {
  clients: 'Клиенты',
  active_instructors: 'Активные инструкторы',
  upcoming_lessons: 'Предстоящие занятия',
  current_lessons: 'Занятия сейчас',
  active_rentals: 'Выданные аренды',
  overdue_rentals: 'Просроченные аренды',
  conflicting_bookings: 'Заблокированные брони',
  total_units: 'Всего экземпляров',
  available_units: 'Доступные, кроме выданных',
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
    const [clients, instructors, lessons, rentals, overdue, conflicts, units] = await Promise.all([
      adminApi.clients(),
      adminApi.instructors(),
      adminApi.bookings('lesson'),
      adminApi.bookings('rental'),
      adminApi.overdueRentals(),
      adminApi.rentalConflicts(),
      adminApi.units(),
    ]);
    const now = Date.now();
    const confirmedLessons = lessons.filter(lesson => lesson.status === 'confirmed');
    const issuedRentals = rentals.filter(rental => rental.status === 'issued');
    const issuedUnits = new Set(issuedRentals.flatMap(rental => rental.equipmentUnitIds ?? []));
    data.value = {
      clients: clients.length,
      active_instructors: instructors.filter(instructor => instructor.isActive).length,
      upcoming_lessons: confirmedLessons.filter(lesson => Date.parse(lesson.start) > now).length,
      current_lessons: confirmedLessons.filter(lesson =>
        Date.parse(lesson.start) <= now && now < Date.parse(lesson.end)
      ).length,
      active_rentals: issuedRentals.length,
      overdue_rentals: overdue.length,
      conflicting_bookings: new Set(conflicts.map(conflict => conflict.blocked_booking_id)).size,
      total_units: units.length,
      available_units: units.filter(unit => unit.status === 'available' && !issuedUnits.has(Number(unit.id))).length,
      issued_units: issuedUnits.size,
      maintenance_units: units.filter(unit => unit.status === 'maintenance').length,
    };
  } catch (e) {
    data.value = null;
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
