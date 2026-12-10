<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import { useRouter } from 'vue-router';
import { authApi } from '@/api';
import { auth } from '@/stores/auth';
import type { User } from '@/types';

type Profile = Pick<User, 'name' | 'email' | 'phone'>;
const router = useRouter();
const fields = ['name', 'email', 'phone'] as const;
const profile = reactive<Profile>({ name: '', email: '', phone: '' });
const saved = ref<Profile | null>(null);
const password = reactive({ current: '', next: '', repeat: '' });
const loading = ref(false);
const saving = ref(false);
const changing = ref(false);
const profileError = ref('');
const passwordError = ref('');
const profileResult = ref('');
const passwordResult = ref('');
const changed = computed(() => {
  const body: Partial<Profile> = {};
  for (const key of fields) {
    const value = profile[key].trim();
    if (value !== saved.value?.[key]) body[key] = value;
  }
  return body;
});

function setProfile(user: User) {
  auth.user = user;
  const values = { name: user.name, email: user.email, phone: user.phone ?? '' };
  Object.assign(profile, values);
  saved.value = values;
}

async function handleError(error: unknown, fallback: string) {
  if (!auth.user) await router.replace({ path: '/login', query: { next: '/profile' } });
  return error instanceof Error ? error.message : fallback;
}

async function load() {
  loading.value = true;
  profileError.value = '';
  try {
    setProfile(await authApi.me());
  } catch (error) {
    profileError.value = await handleError(error, 'Не удалось загрузить профиль.');
  } finally {
    loading.value = false;
  }
}

async function save() {
  if (saving.value || !saved.value || !Object.keys(changed.value).length) return;
  saving.value = true;
  profileError.value = '';
  profileResult.value = '';
  try {
    setProfile(await authApi.updateProfile(changed.value));
    profileResult.value = 'Профиль обновлён.';
  } catch (error) {
    profileError.value = await handleError(error, 'Не удалось сохранить профиль.');
  } finally {
    saving.value = false;
  }
}

async function changePassword() {
  if (changing.value) return;
  passwordError.value = '';
  passwordResult.value = '';
  const bytes = new TextEncoder().encode(password.next).length;
  if (!password.next.trim() || bytes < 8 || bytes > 72) {
    passwordError.value = 'Новый пароль должен содержать от 8 до 72 байт и хотя бы один непробельный символ.';
    return;
  }
  if (password.next === password.current || password.next !== password.repeat) {
    passwordError.value = password.next === password.current ? 'Новый пароль должен отличаться от текущего.' : 'Новые пароли не совпадают.';
    return;
  }
  changing.value = true;
  try {
    await authApi.changePassword({ current_password: password.current, new_password: password.next });
    Object.assign(password, { current: '', next: '', repeat: '' });
    passwordResult.value = 'Пароль изменён.';
  } catch (error) {
    passwordError.value = await handleError(error, 'Не удалось изменить пароль.');
  } finally {
    changing.value = false;
  }
}

onMounted(load);
</script>

<template>
  <main class="container section form-stack">
    <h1 class="h1">Настройки профиля</h1>
    <p v-if="loading" role="status">Загружаем профиль…</p>
    <p v-if="profileError" class="state-error" role="alert">{{ profileError }}</p>
    <button v-if="!loading && !saved" type="button" class="btn btn--outline" @click="load">Повторить загрузку</button>
    <form v-if="saved" class="card panel form-stack" @submit.prevent="save">
      <h2 class="h3">Личные данные</h2>
      <label>Имя<input v-model.trim="profile.name" class="field" autocomplete="name" minlength="2" maxlength="100" required :disabled="saving"></label>
      <label>Email<input v-model.trim="profile.email" class="field" type="email" autocomplete="email" maxlength="255" required :disabled="saving"></label>
      <label>Телефон<input v-model.trim="profile.phone" class="field" type="tel" autocomplete="tel" pattern="[+]7[0-9]{10}" placeholder="+79991234567" required :disabled="saving"></label>
      <p v-if="profileResult" role="status">{{ profileResult }}</p>
      <button class="btn btn--primary" :disabled="saving || !Object.keys(changed).length">Сохранить профиль</button>
    </form>

    <form v-if="saved" class="card panel form-stack" @submit.prevent="changePassword">
      <h2 class="h3">Смена пароля</h2>
      <label>Текущий пароль<input v-model="password.current" class="field" type="password" autocomplete="current-password" required :disabled="changing"></label>
      <label>Новый пароль<input v-model="password.next" class="field" type="password" autocomplete="new-password" required :disabled="changing"></label>
      <label>Повторите новый пароль<input v-model="password.repeat" class="field" type="password" autocomplete="new-password" required :disabled="changing"></label>
      <p v-if="passwordError" class="state-error" role="alert">{{ passwordError }}</p>
      <p v-if="passwordResult" role="status">{{ passwordResult }}</p>
      <button class="btn btn--primary" :disabled="changing">Изменить пароль</button>
    </form>
  </main>
</template>
