<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { catalogApi, adminApi, type RentalConflict } from '@/api';
import AdminEntities from '@/components/AdminEntities.vue';
import AdminInstructors from '@/components/AdminInstructors.vue';
import ReplaceRentalUnit from '@/components/ReplaceRentalUnit.vue';
import AdminDashboard from '@/components/AdminDashboard.vue';
import { lessonActions, rentalActions } from '@/bookingRules';
import { useCurrentTime } from '@/useCurrentTime';
import type { Lesson, Equipment, Booking, BookingStatus, BookingType } from '@/types';

type Tab = 'bookings' | 'lessons' | 'equipment' | 'manage' | 'instructors' | 'dashboard';

const tab = ref<Tab>('lessons');

const lessons = ref<Lesson[]>([]);
const equipment = ref<Equipment[]>([]);

const error = ref('');
const loading = ref(false);

const tabs: { id: Tab; title: string }[] = [
  { id: 'dashboard', title: 'Статистика' },
  { id: 'bookings', title: 'Бронирования' },
  { id: 'lessons', title: 'Услуги' },
  { id: 'equipment', title: 'Оборудование' },
  { id: 'instructors', title: 'Инструкторы' },
  { id: 'manage', title: 'Управление справочниками' },
];

const bookings = ref<Booking[]>([]);
const bookingType = ref<BookingType>('lesson');
const updating = ref(false);
const replacementId = ref<number>();
async function replacementSaved() {
  replacementId.value = undefined;
  await load();
}
watch([tab, bookingType], () => { replacementId.value = undefined; });
const now = useCurrentTime();
const rentalView = ref<'all' | 'overdue'>('all');
const overdueIds = ref(new Set<number>());
const conflicts = ref<RentalConflict[]>([]);
const isOverdue = (booking: Booking) => booking.type === 'rental' && overdueIds.value.has(booking.id);
const visibleBookings = computed(() => bookings.value.filter(booking =>
  booking.type !== 'rental' || rentalView.value === 'all' || isOverdue(booking)
));
function conflictingRentals(booking: Booking) {
  return booking.type === 'rental'
    ? conflicts.value.filter(conflict => conflict.issued_booking_id === booking.id)
    : [];
}
 function dateTime(value: string) {
  return new Date(value).toLocaleString('ru-RU', {timeZone:'Europe/Moscow'});
}
function transitions(b: Booking): BookingStatus[] {
  if (b.type === 'lesson') return b.status === 'confirmed' ? lessonActions(b.start, b.end, now.value) : [];
  return rentalActions(b.status, b.start, b.end, now.value);
}
const labels: Record<BookingStatus,string> = {pending:'Ожидает',confirmed:'Подтверждено',cancelled:'Отменено',completed:'Завершено',no_show:'Неявка',issued:'Выдано',returned:'Возвращено'};
async function update(b: Booking, status: BookingStatus) {
  if (updating.value || !transitions(b).includes(status) || !confirm('Изменить статус бронирования?')) return;
  updating.value=true;
  try { await adminApi.setBookingStatus(b.id,b.type,status); await load(); }
  catch(e) { await load(); error.value=e instanceof Error?e.message:'Не удалось изменить статус'; }
  finally {updating.value=false;}
}

function formatPrice(value: number): string {
  return Number(value).toLocaleString('ru-RU');
}

let loadVersion = 0;
async function load() {
  const version = ++loadVersion;
  error.value = '';

  loading.value = true;

  try {
    if (tab.value === 'bookings') {
      const type = bookingType.value;
      const [result, overdue, rentalConflicts] = await Promise.all([
        adminApi.bookings(type),
        type === 'rental' ? adminApi.overdueRentals() : [],
        type === 'rental' ? adminApi.rentalConflicts() : [],
      ]);
      if (version === loadVersion) {
        bookings.value = result;
        overdueIds.value = new Set(overdue.map(booking => booking.id));
        conflicts.value = rentalConflicts;
      }
    }
    if (tab.value === 'lessons') {
      lessons.value = await adminApi.services();
    }

    if (tab.value === 'equipment') {
      equipment.value = await catalogApi.equipment();
    }
  } catch {
    if (version === loadVersion) error.value = 'Не удалось загрузить';
  } finally {
    if (version === loadVersion) loading.value = false;
  }
}

watch([tab,bookingType], load, { immediate: true });
</script>

<template>
  <div class="container section section--top">
    <h1 class="h1">Администрирование</h1>
    <RouterLink class="btn btn--outline btn--sm" to="/profile">Настройки профиля</RouterLink>

    <p class="lead">
      Просмотр данных курорта и управление системой.
    </p>

    <div class="filters">
      <button
        v-for="t in tabs"
        :key="t.id"
        type="button"
        class="filter-pill"
        :class="{ 'filter-pill--active': tab === t.id }"
        @click="tab = t.id"
      >
        {{ t.title }}
      </button>
    </div>

    <div class="card panel">
      <AdminDashboard v-if="tab === 'dashboard'" />
      <AdminEntities v-else-if="tab === 'manage'" />
      <AdminInstructors v-else-if="tab === 'instructors'" />
      <template v-else-if="tab === 'bookings'">
        <label>Тип записи <select v-model="bookingType" class="field"><option value="lesson">Занятия</option><option value="rental">Аренда</option></select></label>
        <label v-if="bookingType === 'rental'">Показать<select v-model="rentalView" class="field"><option value="all">Все аренды</option><option value="overdue">Просроченные</option></select></label>
        <p v-if="loading">Загрузка...</p>
        <p v-else-if="error" class="state-error">{{error}} <button class="btn btn--outline" @click="load">Повторить</button></p>
        <p v-else-if="!visibleBookings.length">Записей нет.</p>
        <div v-for="b in (!loading && !error ? visibleBookings : [])" :key="b.id" class="booking-line">
          <div>
            <b>{{b.title}}</b>
            <p>{{b.clientName}} · {{dateTime(b.start)}} — {{dateTime(b.end)}} (МСК) · {{labels[b.status]}} · {{b.total}} ₽</p>
            <p v-if="b.issuedAt">Фактическая выдача {{dateTime(b.issuedAt)}}</p>
            <p v-if="b.returnedAt">Фактический возврат {{dateTime(b.returnedAt)}}</p>
            <p v-if="b.type === 'rental' && isOverdue(b)" class="state-error">Возврат просрочен</p>
            <p v-for="conflict in conflictingRentals(b)" :key="conflict.blocked_booking_id + '-' + conflict.equipment_unit_id" class="state-error">
              Конфликт с бронью №{{ conflict.blocked_booking_id }} · экземпляр №{{ conflict.equipment_unit_id }} · {{ dateTime(conflict.blocked_starts_at) }} (МСК)
            </p>
          </div>
          <div v-if="replacementId !== b.id">
            <button v-if="b.type === 'rental' && ['pending', 'confirmed'].includes(b.status) && Date.parse(b.end) > now && b.equipmentUnitIds?.length"
              type="button" class="btn btn--outline btn--sm" :disabled="updating || replacementId != null" @click="replacementId = b.id">Заменить экземпляр</button>
            <button v-for="s in transitions(b)" :key="s" class="btn btn--outline btn--sm" :disabled="updating || replacementId != null" @click="update(b,s)">{{labels[s]}}</button></div>
          <ReplaceRentalUnit v-else :booking-id="b.id" :unit-ids="b.equipmentUnitIds ?? []" @cancel="replacementId = undefined" @saved="replacementSaved" />
        </div>
      </template>

      <template v-else>
        <p v-if="loading" class="muted">
          Загрузка...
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

        <div v-else class="table-wrap">
          <table class="table">
            <thead>
              <tr>
                <th>ID</th>
                <th>Название</th>
                <th>Информация</th>
                <th>Статус</th>
              </tr>
            </thead>

            <tbody v-if="tab === 'lessons'">
              <tr v-for="lesson in lessons" :key="lesson.id">
                <td>{{ lesson.id }}</td>

                <td>{{ lesson.title }}</td>

                <td>
                  {{ formatPrice(lesson.price) }} ₽
                  · {{ lesson.durationMin }} мин
                </td>

                <td>
                  {{ lesson.active ? 'Активна' : 'Неактивна' }}
                </td>
              </tr>

              <tr v-if="!lessons.length">
                <td colspan="4">
                  Услуг пока нет.
                </td>
              </tr>
            </tbody>

            <tbody v-if="tab === 'equipment'">
              <tr v-for="item in equipment" :key="item.id">
                <td>{{ item.id }}</td>

                <td>{{ item.title }}</td>

                <td>
                  {{ formatPrice(item.pricePerHour) }} ₽/час
                  · {{ item.stock }} шт.
                </td>

                <td>
                  {{ item.category }}
                </td>
              </tr>

              <tr v-if="!equipment.length">
                <td colspan="4">
                  Оборудования пока нет.
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
    </div>

  </div>
</template>

