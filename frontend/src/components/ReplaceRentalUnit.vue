<script setup lang="ts">
import { computed, ref } from 'vue';
import { resortApi, type EquipmentUnit } from '@/api/resort';

const props = defineProps<{ bookingId: number; unitIds: number[] }>();
const emit = defineEmits<{ saved: []; cancel: [] }>();
const units = ref<EquipmentUnit[]>([]);
const oldId = ref<number>();
const newId = ref<number>();
const reason = ref('');
const busy = ref(false);
const loaded = ref(false);
const error = ref('');
const assigned = computed(() => units.value.filter(unit => props.unitIds.includes(unit.id)));
const candidates = computed(() => {
  const current = assigned.value.find(unit => unit.id === oldId.value);
  return current ? units.value.filter(unit => unit.status === 'available' &&
    unit.equipment_id === current.equipment_id && unit.size === current.size &&
    !props.unitIds.includes(unit.id)) : [];
});
async function load() {
  busy.value = true;
  error.value = '';
  try {
    units.value = await resortApi.units();
    oldId.value = assigned.value[0]?.id;
    loaded.value = true;
  } catch (e) {
    error.value = (e as Error).message;
  } finally { busy.value = false; }
}
async function save() {
  if (busy.value || !oldId.value || !newId.value || !reason.value.trim() ||
      !candidates.value.some(unit => unit.id === newId.value)) return;
  busy.value = true;
  error.value = '';
  try {
    await resortApi.replaceUnit(props.bookingId, {
      old_unit_id: oldId.value, new_unit_id: newId.value, reason: reason.value.trim(),
    });
    emit('saved');
  } catch (e) {
    error.value = (e as Error).message;
  } finally { busy.value = false; }
}
void load();
</script>

<template>
  <form class="form-stack" @submit.prevent="save">
    <h3 class="h3">Замена в брони №{{ bookingId }}</h3>
    <p v-if="error" class="state-error" role="alert">{{ error }}</p>
    <fieldset v-if="loaded" class="form-stack" :disabled="busy">
      <legend>Экземпляры</legend>
      <label>Текущий экземпляр
        <select v-model="oldId" class="field" required @change="newId = undefined">
          <option v-for="unit in assigned" :key="unit.id" :value="unit.id">{{ unit.inventory_number }} · {{ unit.size }}</option>
        </select>
      </label>
      <label>Новый экземпляр
        <select v-model="newId" class="field" required>
          <option :value="undefined" disabled>Выберите экземпляр</option>
          <option v-for="unit in candidates" :key="unit.id" :value="unit.id">{{ unit.inventory_number }} · {{ unit.size }}</option>
        </select>
      </label>
      <p v-if="!candidates.length">Доступных экземпляров той же модели и размера нет.</p>
      <label>Причина замены<textarea v-model="reason" class="field" required maxlength="500"></textarea></label>
      <button class="btn btn--primary btn--sm" :disabled="!newId || !reason.trim()">Подтвердить замену</button>
    </fieldset>
    <button v-else-if="error" type="button" class="btn btn--outline btn--sm" :disabled="busy" @click="load">Повторить</button>
    <p v-if="busy" role="status">Подождите…</p>
    <button type="button" class="btn btn--outline btn--sm" :disabled="busy" @click="emit('cancel')">Закрыть</button>
  </form>
</template>
