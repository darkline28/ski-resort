<script setup lang="ts">
import { computed } from 'vue';

type Size = { size: string; available_quantity: number };
const props = defineProps<{
  isSet: boolean;
  setItems: { category_id: number; category_name: string }[];
  setOptions: Record<number, Size[]>;
  rentalSizes: Size[];
  selectedAvailable: number;
  availabilityChecked: boolean;
  availabilityLoading: boolean;
  rentalDatesValid: boolean;
}>();
defineEmits<{ refresh: [] }>();
const setSizes = defineModel<Record<number, string>>('setSizes', { required: true });
const size = defineModel<string>('size', { required: true });
const quantity = defineModel<number>('quantity', { required: true });
const rentalStart = defineModel<string>('rentalStart', { required: true });
const rentalEnd = defineModel<string>('rentalEnd', { required: true });

const quantityLimit = computed(() => {
  if (!props.isSet) return props.selectedAvailable;
  if (!props.setItems.length) return 0;
  return Math.min(...props.setItems.map(({ category_id }) =>
    props.setOptions[category_id]?.find(option => option.size === setSizes.value[category_id])?.available_quantity ?? 0,
  ));
});
</script>

<template>
  <template v-if="isSet && availabilityChecked">
    <label v-for="entry in setItems" :key="entry.category_id">
      {{ entry.category_name }} — размер
      <select v-model="setSizes[entry.category_id]" class="field" required>
        <option value="">Выберите размер</option>
        <option v-for="o in (setOptions[entry.category_id] || [])" :key="o.size" :value="o.size">{{ o.size }} (комплектов: {{ o.available_quantity }})</option>
      </select>
      <span v-if="!setOptions[entry.category_id]?.length" class="state-error">Нет в наличии</span>
    </label>
  </template>
  <label v-if="!isSet && rentalSizes.length">
    Размер
    <select
      v-model="size"
      class="field"
      required
    >
      <option
        v-for="option in rentalSizes"
        :key="option.size"
        :value="option.size"
      >
        {{ option.size }} (доступно: {{ option.available_quantity }})
      </option>
    </select>
  </label>

  <label>
    Количество
    <input
      v-model.number="quantity"
      class="field"
      type="number"
      min="1"
      :max="quantityLimit || undefined"
      step="1"
      required
    />
  </label>

  <p class="muted">Время указывается по Москве (МСК).</p>
  <label>
    Начало аренды
    <input
      v-model="rentalStart"
      class="field"
      type="datetime-local"
      required
    />
  </label>

  <label>
    Конец аренды
    <input
      v-model="rentalEnd"
      class="field"
      type="datetime-local"
      :min="rentalStart || undefined"
      required
    />
  </label>

  <p v-if="availabilityLoading" class="muted">Проверяем наличие...</p>
  <p v-else-if="!isSet && rentalDatesValid && availabilityChecked && !rentalSizes.length" class="muted">На выбранный период оборудование недоступно.</p>
  <button v-if="rentalDatesValid && !availabilityLoading" type="button" class="btn btn--outline btn--sm" @click="$emit('refresh')">Обновить наличие</button>
  <p v-if="rentalStart && rentalEnd && !rentalDatesValid" class="state-error">Выберите будущий период длительностью целое число часов.</p>
</template>
