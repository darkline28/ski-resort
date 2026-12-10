<script setup lang="ts">
import { ref, watch } from 'vue';
import { resortApi, type EquipmentEvent } from '@/api/resort';

const props = defineProps<{ unitId: number; revision: number }>();
const events = ref<EquipmentEvent[]>([]);
const loading = ref(false);
const error = ref('');
const titles: Record<string, string> = {
  created: 'Создан', issued: 'Выдан', returned: 'Возвращён',
  status_changed: 'Изменён статус', maintenance_started: 'Отправлен на техобслуживание',
  maintenance_completed: 'Техобслуживание завершено', replaced_out: 'Исключён при замене',
  replaced_in: 'Добавлен при замене',
};
const statuses: Record<string, string> = {
  available: 'Доступен', maintenance: 'На техобслуживании', written_off: 'Списан',
};
let version = 0;
async function load() {
  const request = ++version;
  loading.value = true;
  error.value = '';
  events.value = [];
  try {
    const result = await resortApi.history(props.unitId);
    if (request === version) events.value = result;
  } catch (e) {
    if (request === version) error.value = (e as Error).message;
  } finally {
    if (request === version) loading.value = false;
  }
}
watch(() => [props.unitId, props.revision], load, { immediate: true });
</script>

<template>
  <section class="form-stack">
    <h3 class="h3">Журнал событий</h3>
    <p v-if="loading" role="status">Загружаем журнал…</p>
    <p v-else-if="error" role="alert" class="state-error">{{ error }}</p>
    <p v-else-if="!events.length">В журнале пока нет записей.</p>
    <ul v-else>
      <li v-for="event in events" :key="event.id">
        <b>{{ titles[event.action] ?? event.action }}</b>
        · {{ new Date(event.occurred_at).toLocaleString('ru-RU', { timeZone: 'Europe/Moscow' }) }} (МСК)
        <p v-if="event.new_status">{{ event.previous_status ? (statuses[event.previous_status] ?? event.previous_status) + ' → ' : '' }}{{ statuses[event.new_status] ?? event.new_status }}</p>
        <p v-if="event.booking_id">Бронь №{{ event.booking_id }}</p>
        <p v-if="event.reason">Причина {{ event.reason }}</p>
        <p v-if="event.actor_user_id">Пользователь №{{ event.actor_user_id }}</p>
      </li>
    </ul>
    <button type="button" class="btn btn--outline btn--sm" :disabled="loading" @click="load">{{ error ? 'Повторить' : 'Обновить журнал' }}</button>
  </section>
</template>
