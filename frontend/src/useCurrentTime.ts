import { onMounted, onUnmounted, ref } from 'vue';

export function useCurrentTime() {
  const now = ref(Date.now());
  let interval: ReturnType<typeof setInterval> | undefined;
  onMounted(() => {
    interval = setInterval(() => { now.value = Date.now(); }, 1000);
  });
  onUnmounted(() => clearInterval(interval));
  return now;
}
