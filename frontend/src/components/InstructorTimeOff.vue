<script setup lang="ts">
import { ref, watch } from 'vue';
import { resortApi, type Interval, type TimeOff } from '@/api/resort';

const props = defineProps<{ date: string; schedules: Interval[]; blocks: TimeOff[] }>();
const emit = defineEmits<{ changed: [] }>();
const editing = ref<number>();
const start = ref('');
const end = ref('');
const reason = ref('');
const busy = ref(false);
const error = ref('');
const time = (value: string) => new Date(value).toLocaleTimeString('ru-RU', {
  timeZone: 'Europe/Moscow', hour: '2-digit', minute: '2-digit',
});
function reset() {
  editing.value = undefined;
  start.value = '';
  end.value = '';
  reason.value = '';
  error.value = '';
}
function edit(block: TimeOff) {
  editing.value = block.id;
  start.value = time(block.starts_at);
  end.value = time(block.ends_at);
  reason.value = block.reason ?? '';
  error.value = '';
}
watch(() => props.date, reset);
async function save() {
  if (busy.value || !start.value || !end.value) return;
  const starts_at = props.date + 'T' + start.value + ':00+03:00';
  const ends_at = props.date + 'T' + end.value + ':00+03:00';
  if (Date.parse(starts_at) <= Date.now() || Date.parse(ends_at) <= Date.parse(starts_at)) {
    error.value = 'Начало должно быть в будущем, а конец позже начала.';
    return;
  }
  if (!props.schedules.some(slot => Date.parse(slot.starts_at) <= Date.parse(starts_at) &&
      Date.parse(slot.ends_at) >= Date.parse(ends_at))) {
    error.value = 'Выберите время внутри одной рабочей смены.';
    return;
  }
  busy.value = true;
  error.value = '';
  try {
    await resortApi.saveTimeOff({ starts_at, ends_at, reason: reason.value.trim() }, editing.value);
    reset();
    emit('changed');
  } catch (e) {
    error.value = (e as Error).message;
  } finally { busy.value = false; }
}
async function remove(block: TimeOff) {
  if (busy.value || !confirm('Удалить блокировку времени?')) return;
  busy.value = true;
  error.value = '';
  try {
    await resortApi.deleteTimeOff(block.id);
    if (editing.value === block.id) reset();
    emit('changed');
  } catch (e) {
    error.value = (e as Error).message;
  } finally { busy.value = false; }
}
</script>

<template>
  <section class="form-stack">
    <h3 class="h3">Блокировки времени</h3>
    <p v-if="!blocks.length">На эту дату блокировок нет.</p>
    <div v-for="block in blocks" :key="block.id" class="booking-line">
      <div>
        <b>{{ time(block.starts_at) }} — {{ time(block.ends_at) }}</b>
        <p v-if="block.reason">{{ block.reason }}</p>
      </div>
      <div class="filters">
        <button v-if="Date.parse(block.starts_at) > Date.now()" type="button" class="btn btn--outline btn--sm" :disabled="busy" @click="edit(block)">Изменить</button>
        <button type="button" class="btn btn--outline btn--sm" :disabled="busy" @click="remove(block)">Удалить</button>
      </div>
    </div>
    <p v-if="error" class="state-error" role="alert">{{ error }}</p>
    <form v-if="schedules.length" class="form-stack" @submit.prevent="save">
      <fieldset class="form-stack" :disabled="busy">
        <legend>{{ editing ? 'Изменить блокировку' : 'Заблокировать время' }} (МСК)</legend>
        <label>Начало<input v-model="start" type="time" class="field" required /></label>
        <label>Конец<input v-model="end" type="time" class="field" required /></label>
        <label>Причина<textarea v-model="reason" class="field" maxlength="500"></textarea></label>
        <button class="btn btn--primary btn--sm">{{ editing ? 'Сохранить' : 'Добавить блокировку' }}</button>
        <button v-if="editing" type="button" class="btn btn--outline btn--sm" @click="reset">Отменить редактирование</button>
      </fieldset>
    </form>
  </section>
</template>
