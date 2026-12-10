
<script setup lang="ts">
import { computed, ref } from 'vue';
import { useRoute } from 'vue-router';
const route = useRoute();

const props = defineProps<{
  item: {
    id: number | string;
    title?: string;
    name?: string;
    description?: string;
    bio?: string | null;
    imageUrl?: string | null;
    photoUrl?: string | null;
    price?: number;
    pricePerHour?: number;
    durationMin?: number;
    specialization?: string;
    experienceYears?: number;
    isActive?: boolean;
    active?: boolean;
    category?: string;
  };
  kind: string;
}>();

const equipmentPhotos = new Map([
  ['ski', '/images/eq-ski.jpg'],
  ['лыжи', '/images/eq-ski.jpg'],
  ['snowboard', '/images/eq-snowboard.jpg'],
  ['сноуборды', '/images/eq-snowboard.jpg'],
  ['boots', '/images/eq-boots.jpg'],
  ['ботинки', '/images/eq-boots.jpg'],
  ['лыжные ботинки', '/images/eq-boots.jpg'],
  ['ботинки для сноуборда', '/images/eq-boots.jpg'],
  ['helmet', '/images/eq-helmet.jpg'],
  ['шлемы', '/images/eq-helmet.jpg'],
]);
const isEquipmentSet = computed(
  () => props.kind === 'equipment' && props.item.category === 'kit'
);

const fallbackPhoto = computed(() => {
  if (props.kind === 'instructors') return '/images/instructor-placeholder.svg';
  if (props.kind === 'lessons') return '/images/lesson-individual.jpg';
  const category = props.item.category?.trim().toLowerCase().replace(/^демо:\s*/, '') ?? '';
  return equipmentPhotos.get(category) ?? '/images/equipment-placeholder.svg';
});

const preferredPhoto = computed(() => props.item.imageUrl?.trim() || props.item.photoUrl?.trim());
const failedPhoto = ref<string>();
const photo = computed(() =>
  preferredPhoto.value && preferredPhoto.value !== failedPhoto.value
    ? preferredPhoto.value
    : fallbackPhoto.value
);

function useFallbackPhoto() {
  if (photo.value !== fallbackPhoto.value) failedPhoto.value = preferredPhoto.value;
}
const price = computed(
  () => props.item.price ?? props.item.pricePerHour
);

const formattedPrice = computed(() => {
  if (price.value === undefined || price.value === null) return '';

  return Number(price.value).toLocaleString('ru-RU');
});

const isUnavailable = computed(() => {
  return props.item.isActive === false || props.item.active === false;
});

const bookingQuery = computed(() => ({
  type: isEquipmentSet.value ? 'set' : props.kind === 'equipment' ? 'rental' : 'lesson',
  id: String(props.item.id),
  instructor: typeof route.query.instructor === 'string' ? route.query.instructor : undefined,
}));
</script>

<template>
  <article class="item-card">
    <img
      class="item-card__photo photo"
      :src="photo"
      @error="useFallbackPhoto"
      :alt="item.title || item.name || 'Montis'"
    />

    <h3 class="item-card__title">
      {{ item.title || item.name }}
    </h3>

    <p class="item-card__text">
      {{ item.description || item.bio || item.specialization }}
    </p>

    <div v-if="item.durationMin" class="item-card__meta">
      {{ item.durationMin }} мин
    </div>

    <div
      v-if="kind === 'instructors' && item.experienceYears !== undefined"
      class="item-card__meta"
    >
      Опыт работы: {{ item.experienceYears }} лет
    </div>

    <div v-if="formattedPrice" class="item-card__price">
      от {{ formattedPrice }} ₽{{ kind === 'equipment' ? '/час' : '' }}
    </div>

    <RouterLink v-if="kind === 'instructors' && !isUnavailable" class="btn btn--primary" :to="{path:'/lessons',query:{instructor:String(item.id)}}">Выбрать услугу</RouterLink>

    <button
      v-else-if="isUnavailable"
      type="button"
      class="btn btn--primary"
      disabled
    >
      Недоступно
    </button>

    <RouterLink
      v-else
      class="btn btn--primary"
      :to="{
        path: '/booking',
        query: bookingQuery,
      }"
    >
      {{ kind === 'equipment' ? 'Арендовать' : 'Забронировать' }}
    </RouterLink>
  </article>
</template>
