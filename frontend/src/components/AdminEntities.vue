<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { adminApi, catalogApi } from '@/api';
import UnitEventLog from '@/components/UnitEventLog.vue';
import EquipmentUnitHistory from '@/components/EquipmentUnitHistory.vue';

type Field = { key: string; label: string; type?: string; required?: boolean; choices?: string[]; min?: number; createOnly?: boolean };
const resources: Record<string, {title:string; fields:Field[]}> = {
  services:{title:'Услуги',fields:[{key:'name',label:'Название',required:true},{key:'duration_minutes',label:'Длительность (мин.)',type:'number',min:1,required:true},{key:'price',label:'Цена',type:'number',min:0,required:true},{key:'description',label:'Описание'},{key:'is_active',label:'Активность',choices:['true','false']}]},
  instructors:{title:'Редактирование инструкторов',fields:[{key:'specialization',label:'Специализация',required:true},{key:'experience_years',label:'Стаж (лет)',type:'number',min:0,required:true},{key:'description',label:'Описание'},{key:'image_url',label:'Ссылка на фото'},{key:'is_active',label:'Активность',choices:['true','false']}]},
  equipment:{title:'Оборудование',fields:[{key:'category_id',label:'ID категории',type:'number',min:1,required:true},{key:'name',label:'Название',required:true},{key:'price_per_hour',label:'Цена за час',type:'number',min:0,required:true},{key:'description',label:'Описание'},{key:'image_url',label:'Ссылка на фото'}]},
  'equipment/units':{title:'Экземпляры оборудования',fields:[{key:'equipment_id',label:'ID модели',type:'number',min:1,required:true,createOnly:true},{key:'inventory_number',label:'Инвентарный номер',required:true},{key:'size',label:'Размер',required:true},{key:'status',label:'Статус',choices:['available','maintenance','written_off'],required:true}]},
  'equipment/sets':{title:'Комплекты',fields:[{key:'name',label:'Название',required:true},{key:'sport_type',label:'Вид спорта',choices:['ski','snowboard'],required:true},{key:'age_group',label:'Возраст',choices:['adult','child'],required:true},{key:'price_per_hour',label:'Цена за час',type:'number',min:0,required:true},{key:'items',label:'Состав: ID категории и количество через двоеточие, позиции через запятую (1:1,5:1)',required:true},{key:'description',label:'Описание'},{key:'is_active',label:'Активность',choices:['true','false']}]},
  schedules:{title:'Расписание',fields:[{key:'starts_at',label:'Начало (МСК)',type:'datetime-local',required:true},{key:'ends_at',label:'Конец (МСК)',type:'datetime-local',required:true}]}
};
const resource=ref('services'), id=ref<number|null>(null), instructorId=ref<number|null>(null), values=ref<Record<string,string>>({}), rows=ref<{id:number;name:string}[]>([]), error=ref(''), success=ref(''), busy=ref(false);
const categories = ref<Awaited<ReturnType<typeof catalogApi.equipmentCategories>>>([]);
const instructors = ref<Awaited<ReturnType<typeof adminApi.instructors>>>([]);
const models = ref<Awaited<ReturnType<typeof catalogApi.equipment>>>([]);
const components = ref<{category_id: number; quantity: number}[]>([]);
const baseline = ref<Record<string,string>>({});
const baselineItems = ref('');
const detailLoading = ref(false);
const fields=computed(()=>{
  const list = resources[resource.value].fields.filter(f=>(!id.value || !f.createOnly) && f.key !== 'items');
  if (resource.value === 'equipment') list.push({key:'sport_type',label:'Совместимость',choices:['ski','snowboard','universal'],required:!id.value});
  return list;
});
const path=computed(()=>resource.value==='schedules'?`instructors/${instructorId.value}/schedules`:resource.value);
let loadId=0;
async function load(){
  const token=++loadId;
  rows.value=[]; error.value='';
  try {
    let result:{id:number;name:string}[]=[];
    if (resource.value === 'schedules') instructors.value = await adminApi.instructors();
    if (resource.value === 'equipment' || resource.value === 'equipment/sets') categories.value = await catalogApi.equipmentCategories();
    if (resource.value === 'equipment/units') models.value = await catalogApi.equipment();
    if(resource.value==='services') result=(await adminApi.services()).map(x=>({id:x.id,name:x.title+(x.active?'':' (неактивна)')}));
    if(resource.value==='instructors') result=(await adminApi.instructors()).map(x=>({id:x.id,name:x.name}));
    if(resource.value==='equipment') result=(await catalogApi.equipment()).map(x=>({id:x.id,name:x.title}));
    if(resource.value==='equipment/sets') result=await catalogApi.equipmentSets();
    if(resource.value==='equipment/units') result=(await adminApi.units()).map(x=>({id:Number(x.id),name:String(x.inventory_number)}));
    if(resource.value==='schedules' && Number.isInteger(instructorId.value) && Number(instructorId.value)>0) result=(await adminApi.schedules(Number(instructorId.value))).map(x=>({id:Number(x.id),name:String(x.starts_at)+' — '+String(x.ends_at)}));
    if(token===loadId) rows.value=result;
  } catch(e){if(token===loadId) error.value=e instanceof Error?e.message:'Не удалось загрузить';}
}
watch([resource,instructorId],()=>{id.value=null;values.value={};success.value='';void load();},{immediate:true});
watch([id, resource, instructorId], async ([selectedId, kind, owner], _, onCleanup) => {
  let current = true;
  onCleanup(() => { current = false; });
  values.value = {};
  components.value = [];
  baseline.value = {};
  baselineItems.value = '';
  detailLoading.value = !!selectedId;
  if (!selectedId) return;
  try {
    let data: Record<string, unknown> = {};
    if (kind === 'services' || kind === 'instructors') data = await adminApi.detail(kind, selectedId);
    if (kind === 'equipment') {
      const item = await catalogApi.equipmentItem(selectedId);
      data = { name:item.title, description:item.description, image_url:item.imageUrl, price_per_hour:item.pricePerHour, sport_type:item.sportType,
        category_id:categories.value.find(c=>c.name===item.category || c.code===item.category)?.id };
    }
    if (kind === 'equipment/units') data = (await adminApi.units()).find(row=>row.id === selectedId) ?? {};
    if (kind === 'schedules' && owner) data = (await adminApi.schedules(owner)).find(row=>row.id === selectedId) ?? {};
    if (kind === 'equipment/sets') {
      const set = await catalogApi.equipmentSet(selectedId);
      data = set;
      if (current) components.value = set.items.map(({category_id, quantity})=>({category_id, quantity}));
    }
    if (!current) return;
    for (const field of fields.value) {
      const value = data[field.key];
      if (value == null) continue;
      values.value[field.key] = field.type === 'datetime-local'
        ? new Intl.DateTimeFormat('sv-SE', {timeZone:'Europe/Moscow', year:'numeric', month:'2-digit', day:'2-digit', hour:'2-digit', minute:'2-digit'}).format(new Date(String(value))).replace(' ', 'T')
        : String(value);
    }
    baseline.value = {...values.value};
    baselineItems.value = JSON.stringify(components.value);
  } catch (e) {
    if (current) error.value = e instanceof Error ? e.message : 'Не удалось загрузить запись';
  } finally {
    if (current) detailLoading.value = false;
  }
});
async function submit(){
  if(busy.value || detailLoading.value)return;
  error.value='';success.value='';
  try {
    if(resource.value==='schedules' && (!Number.isInteger(instructorId.value)||Number(instructorId.value)<=0)) throw new Error('Укажите ID инструктора');
    if(resource.value==='instructors' && !id.value) throw new Error('Для назначения нового инструктора используйте вкладку «Инструкторы».');
    const body:Record<string,unknown>={};
    for(const f of fields.value){
      const v=String(values.value[f.key]??'').trim();
      if (id.value && v === (baseline.value[f.key] ?? '')) continue;
      if(!v){if(!id.value && f.required)throw new Error('Заполните поле: '+f.label);continue;}
      if(f.type==='number'){const n=Number(v);if(!Number.isInteger(n)||n<(f.min??0))throw new Error('Некорректное значение: '+f.label);body[f.key]=n;}
      else if(f.type==='datetime-local'){if(!Number.isFinite(Date.parse(v+':00+03:00')))throw new Error('Некорректная дата');body[f.key]=v+':00+03:00';}
      else body[f.key]=f.key==='is_active'?v==='true':v;
    }
    if (resource.value === 'equipment/sets' && (!id.value || JSON.stringify(components.value) !== baselineItems.value)) {
      const items = components.value;
      if (!items.length || items.some(item=>!categories.value.some(c=>c.id === item.category_id) || !Number.isInteger(item.quantity) || item.quantity < 1)) throw new Error('Укажите категорию и количество для каждой позиции');
      if (new Set(items.map(item=>item.category_id)).size !== items.length) throw new Error('Категории в комплекте должны различаться');
      body.items = items;
    }
    if (resource.value === 'equipment/units' && id.value) { 
      if (body.status === 'maintenance' || (baseline.value.status === 'maintenance' && body.status === 'available')) { 
        throw new Error('Для изменения статуса используйте действие техобслуживания.'); 
      } 
    } 
    if(!Object.keys(body).length)throw new Error('Укажите хотя бы одно поле');
    if(body.starts_at && body.ends_at && Date.parse(String(body.starts_at))>=Date.parse(String(body.ends_at)))throw new Error('Конец должен быть позже начала');
    busy.value=true;
    await adminApi.save(path.value,body,id.value??undefined);
    if (resource.value === 'equipment/units' && id.value) historyRevision.value++;
    if (id.value) {
      baseline.value = {...values.value};
      baselineItems.value = JSON.stringify(components.value);
    } else {
      values.value = {};
      components.value = [];
    }
    await load();success.value='Изменения сохранены';
  }catch(e){error.value=e instanceof Error?e.message:'Не удалось сохранить';}finally{busy.value=false;}
}
const maintenanceReason = ref('');
const historyRevision = ref(0);
const unitStatus = computed(() => resource.value === 'equipment/units' && id.value !== null
  ? baseline.value.status : undefined);
watch([resource, id], () => { maintenanceReason.value = ''; });

async function changeMaintenance(status: 'maintenance' | 'available') {
  const unitId = id.value;
  const reason = maintenanceReason.value.trim();
  if (unitId === null || busy.value || detailLoading.value ||
      (status === 'maintenance' ? unitStatus.value !== 'available' || !reason : unitStatus.value !== 'maintenance')) return;
  busy.value = true;
  error.value = '';
  success.value = '';
  try {
    await adminApi.save('equipment/units', { status, ...(reason ? { reason } : {}) }, unitId);
    baseline.value.status = status;
    values.value.status = status;
    maintenanceReason.value = '';
    historyRevision.value++;
    success.value = status === 'maintenance' ? 'Экземпляр отправлен на техобслуживание.' : 'Техобслуживание завершено.';
  } catch (e) {
    error.value = (e as Error).message;
  } finally { busy.value = false; }
}

async function remove(){
  if(busy.value||!id.value||!confirm('Удалить или деактивировать выбранную запись?'))return;
  busy.value=true;error.value='';success.value='';
  try{await adminApi.remove(path.value,id.value);id.value=null;await load();success.value='Запись удалена или деактивирована';}
  catch(e){error.value=e instanceof Error?e.message:'Не удалось удалить';}finally{busy.value=false;}
}
</script>
<template>
  <form class="form-stack" @submit.prevent="submit">
    <label>Раздел<select v-model="resource" class="field" :disabled="busy"><option v-for="(r,key) in resources" :key="key" :value="key">{{r.title}}</option></select></label>
    <label v-if="resource==='schedules'">Инструктор<select v-model="instructorId" class="field" :disabled="busy" required><option :value="null">Выберите инструктора</option><option v-for="person in instructors" :key="person.id" :value="person.id">{{person.name}}</option></select></label>
    <label>Действие<select v-model="id" class="field" :disabled="busy"><option :value="null">{{resource==='instructors'?'Выберите инструктора':'Создать'}}</option><option v-for="r in rows" :key="r.id" :value="r.id">#{{r.id}} — {{r.name}}</option></select></label>
    <p v-if="detailLoading" role="status">Загружаем текущие значения…</p>
    <label v-for="f in fields" :key="f.key">{{f.label}}
      <select v-if="f.key === 'category_id' || f.key === 'equipment_id'" v-model="values[f.key]" class="field" :disabled="busy || detailLoading" :required="!!f.required"><option value="">Выберите</option><option v-for="option in f.key === 'category_id' ? categories.map(c=>({id:c.id,label:c.name})) : models.map(m=>({id:m.id,label:m.title}))" :key="option.id" :value="String(option.id)">{{option.label}}</option></select>
      <select v-else-if="f.choices" v-model="values[f.key]" class="field" :disabled="busy || detailLoading" :required="!id && f.required"><option value="">Не выбрано</option><option v-for="c in f.choices" :key="c" :value="c">{{c}}</option></select>
      <input v-else v-model="values[f.key]" class="field" :type="f.type||'text'" :min="f.min" :step="f.type==='number' ? 1 : undefined" :disabled="busy" :required="!id && f.required"/>
    </label>
    <fieldset v-if="resource === 'equipment/sets'" class="form-stack" :disabled="busy || detailLoading">
      <legend>Состав комплекта</legend>
      <div v-for="(item, index) in components" :key="index" class="form-stack">
        <label>Категория<select v-model="item.category_id" class="field" required><option :value="0" disabled>Выберите категорию</option><option v-for="category in categories" :key="category.id" :value="category.id">{{category.name}}</option></select></label>
        <label>Количество<input v-model.number="item.quantity" class="field" type="number" min="1" step="1" required /></label>
        <button type="button" class="btn btn--outline btn--sm" @click="components.splice(index, 1)">Убрать позицию</button>
      </div>
      <button type="button" class="btn btn--outline btn--sm" @click="components.push({ category_id: 0, quantity: 1 })">Добавить позицию</button>
    </fieldset>
    <p v-if="error" class="state-error" role="alert">{{error}}</p>
    <p v-if="success" role="status">{{success}}</p>
    <template v-if="unitStatus === 'available' || unitStatus === 'maintenance'">
      <label v-if="unitStatus === 'available'">Причина техобслуживания
        <textarea v-model="maintenanceReason" class="field" maxlength="500" :disabled="busy"></textarea>
      </label>
      <button v-if="unitStatus === 'available'" type="button" class="btn btn--outline"
        :disabled="busy || detailLoading || !maintenanceReason.trim()" @click="changeMaintenance('maintenance')">Отправить на техобслуживание</button>
      <button v-else type="button" class="btn btn--outline"
        :disabled="busy || detailLoading" @click="changeMaintenance('available')">Завершить техобслуживание</button>
    </template>
    <button class="btn btn--primary" :disabled="busy || detailLoading">Сохранить</button>
    <button v-if="id && resource!=='equipment/units'" type="button" class="btn btn--outline" :disabled="busy" @click="remove">Удалить / деактивировать</button>
    <button type="button" class="btn btn--outline" :disabled="busy" @click="load">Обновить список</button>
  </form>
  <UnitEventLog v-if="resource === 'equipment/units' && id" :unit-id="id" :revision="historyRevision" />
  <EquipmentUnitHistory v-if="resource === 'equipment/units' && id" :unit-id="id" />
</template>

