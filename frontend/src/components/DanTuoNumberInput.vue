<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import type { LotteryType } from '../types'
import { LOTTERY_CONFIGS } from '../types'

const props = defineProps<{
  modelValue: string
  lotteryType: LotteryType
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
  'betCountChange': [count: number]
}>()

type ZoneKey = 'mainDan' | 'mainTuo' | 'blueDan' | 'blueTuo'
type SlotValue = number | null

const slots = reactive<Record<ZoneKey, SlotValue[]>>({
  mainDan: [],
  mainTuo: [],
  blueDan: [],
  blueTuo: []
})
const errors = ref<string[]>([])
let internalUpdate = false

const config = computed(() => LOTTERY_CONFIGS.find(c => c.type === props.lotteryType))
const isSSQ = computed(() => props.lotteryType === '双色球')
const isDLT = computed(() => props.lotteryType === '大乐透')
const isQLC = computed(() => props.lotteryType === '七乐彩')

const mainLabel = computed(() => isDLT.value ? '前区' : isQLC.value ? '主号' : '红球')
const blueLabel = computed(() => isDLT.value ? '后区' : '蓝球')
const mainMin = computed(() => config.value?.redRange.min ?? 1)
const mainMax = computed(() => config.value?.redRange.max ?? 33)
const blueMin = computed(() => config.value?.blueRange?.min ?? 1)
const blueMax = computed(() => config.value?.blueRange?.max ?? 16)

const zoneDefs = computed(() => {
  const list: { key: ZoneKey; label: string; min: number; max: number; color: 'amber' | 'red' | 'blue'; group: 'main' | 'blue' }[] = [
    { key: 'mainDan', label: mainLabel.value + '胆码', min: 1, max: isSSQ.value ? 5 : isDLT.value ? 4 : 6, color: 'amber', group: 'main' },
    { key: 'mainTuo', label: mainLabel.value + '拖码', min: 2, max: isSSQ.value ? 19 : isDLT.value ? 17 : 15, color: 'red', group: 'main' }
  ]
  if (isDLT.value) {
    list.push(
      { key: 'blueDan', label: '后区胆码', min: 0, max: 1, color: 'amber', group: 'blue' },
      { key: 'blueTuo', label: '后区拖码', min: 2, max: 11, color: 'blue', group: 'blue' }
    )
  } else if (isSSQ.value) {
    list.push({ key: 'blueTuo', label: '蓝球', min: 1, max: 16, color: 'blue', group: 'blue' })
  }
  return list
})

const filled = (arr: SlotValue[]) => arr.filter((n): n is number => n !== null)
const sorted = (arr: SlotValue[]) => filled(arr).sort((a, b) => a - b)

const comb = (n: number, k: number): number => {
  if (n < k || k < 0) return 0
  if (k === 0 || k === n) return 1
  let result = 1
  for (let i = 0; i < k; i++) result = result * (n - i) / (i + 1)
  return Math.round(result)
}

const betCount = computed(() => {
  const mainDan = filled(slots.mainDan).length
  const mainTuo = filled(slots.mainTuo).length
  const blueDan = filled(slots.blueDan).length
  const blueTuo = filled(slots.blueTuo).length

  if (isSSQ.value) {
    if (mainDan < 1 || mainDan > 5 || mainDan + mainTuo < 7 || blueTuo < 1) return 0
    return comb(mainTuo, 6 - mainDan) * blueTuo
  }
  if (isDLT.value) {
    let front = 0
    if (mainDan > 0) {
      if (mainDan > 4 || mainDan + mainTuo < 6) return 0
      front = comb(mainTuo, 5 - mainDan)
    } else {
      if (mainTuo < 5) return 0
      front = comb(mainTuo, 5)
    }
    let back = 0
    if (blueDan > 0) {
      if (blueDan > 1 || blueDan + blueTuo < 3) return 0
      back = comb(blueTuo, 2 - blueDan)
    } else {
      if (blueTuo < 2) return 0
      back = comb(blueTuo, 2)
    }
    return front * back
  }
  if (isQLC.value) {
    if (mainDan < 1 || mainDan > 6 || mainDan + mainTuo < 8) return 0
    return comb(mainTuo, 7 - mainDan)
  }
  return 0
})

const hasAnyValue = computed(() => Object.values(slots).some(arr => arr.some(n => n !== null)))

const defaultSlots = () => {
  slots.mainDan = [null]
  slots.mainTuo = [null, null]
  slots.blueDan = isDLT.value ? [] : []
  slots.blueTuo = isSSQ.value ? [null] : isDLT.value ? [null, null] : []
}

const parseModel = () => {
  if (internalUpdate) return
  defaultSlots()
  if (!props.modelValue) return
  try {
    const obj = JSON.parse(props.modelValue)
    const mainKey = isSSQ.value ? 'red' : isDLT.value ? 'front' : 'main'
    const blueKey = isDLT.value ? 'back' : 'blue'
    const mainAll: number[] = Array.isArray(obj[mainKey]) ? obj[mainKey] : []
    const blueAll: number[] = Array.isArray(obj[blueKey]) ? obj[blueKey] : []
    const mainDan: number[] = Array.isArray(obj?.dan?.[isSSQ.value ? 'red' : isDLT.value ? 'front' : 'main']) ? obj.dan[isSSQ.value ? 'red' : isDLT.value ? 'front' : 'main'] : []
    const mainTuo: number[] = Array.isArray(obj?.tuo?.[isSSQ.value ? 'red' : isDLT.value ? 'front' : 'main']) ? obj.tuo[isSSQ.value ? 'red' : isDLT.value ? 'front' : 'main'] : []
    const blueDan: number[] = isDLT.value && Array.isArray(obj?.dan?.back) ? obj.dan.back : []
    const blueTuo: number[] = isDLT.value && Array.isArray(obj?.tuo?.back) ? obj.tuo.back : []

    if (mainDan.length || mainTuo.length) {
      slots.mainDan = mainDan.length ? [...mainDan] : [null]
      slots.mainTuo = mainTuo.length ? [...mainTuo] : mainAll.filter(n => !mainDan.includes(n))
    } else {
      slots.mainTuo = mainAll.length ? [...mainAll] : [null, null]
    }

    if (isDLT.value) {
      if (blueDan.length || blueTuo.length) {
        slots.blueDan = [...blueDan]
        slots.blueTuo = blueTuo.length ? [...blueTuo] : blueAll.filter(n => !blueDan.includes(n))
      } else {
        slots.blueTuo = blueAll.length ? [...blueAll] : [null, null]
      }
    } else if (isSSQ.value) {
      slots.blueTuo = blueAll.length ? [...blueAll] : [null]
    }
  } catch {
    // 忽略无法解析的旧值，保留默认槽位
  }
}

watch(() => [props.lotteryType, props.modelValue], parseModel, { immediate: true })
watch(betCount, count => emit('betCountChange', count), { immediate: true })

const updateValue = () => {
  const mainDan = sorted(slots.mainDan)
  const mainTuo = sorted(slots.mainTuo)
  const blueDan = sorted(slots.blueDan)
  const blueTuo = sorted(slots.blueTuo)
  const mainAll = [...mainDan, ...mainTuo].sort((a, b) => a - b)
  const blueAll = [...blueDan, ...blueTuo].sort((a, b) => a - b)

  let result: any
  if (isSSQ.value) {
    result = { red: mainAll, blue: blueTuo, dan: { red: mainDan }, tuo: { red: mainTuo } }
  } else if (isDLT.value) {
    result = { front: mainAll, back: blueAll, dan: { front: mainDan, back: blueDan }, tuo: { front: mainTuo, back: blueTuo } }
  } else {
    result = { main: mainAll, special: [], dan: { main: mainDan }, tuo: { main: mainTuo } }
  }

  internalUpdate = true
  emit('update:modelValue', JSON.stringify(result))
  setTimeout(() => { internalUpdate = false }, 0)
}

const zoneRange = (zone: { group: 'main' | 'blue' }) => zone.group === 'main'
  ? { min: mainMin.value, max: mainMax.value }
  : { min: blueMin.value, max: blueMax.value }

const onInput = (zone: { key: ZoneKey; group: 'main' | 'blue' }, index: number, event: Event) => {
  const input = event.target as HTMLInputElement
  const raw = input.value.trim()
  errors.value = []
  if (raw === '') {
    slots[zone.key][index] = null
    updateValue()
    return
  }
  const value = Number(raw)
  const range = zoneRange(zone)
  if (!Number.isInteger(value) || value < range.min || value > range.max) {
    errors.value = ['请输入 ' + range.min + '-' + range.max + ' 之间的整数']
    input.value = ''
    slots[zone.key][index] = null
    updateValue()
    return
  }
  slots[zone.key][index] = value
  updateValue()
}

const onBlur = (zone: { key: ZoneKey; group: 'main' | 'blue' }, index: number, event: Event) => {
  const input = event.target as HTMLInputElement
  const raw = input.value.trim()
  if (raw === '') {
    slots[zone.key][index] = null
    updateValue()
    return
  }
  const value = Number(raw)
  const range = zoneRange(zone)
  if (!Number.isInteger(value) || value < range.min || value > range.max) {
    input.value = ''
    slots[zone.key][index] = null
    updateValue()
    return
  }
  const groupKeys: ZoneKey[] = zone.group === 'main' ? ['mainDan', 'mainTuo'] : ['blueDan', 'blueTuo']
  const duplicate = groupKeys.some(key => slots[key].some((n, i) => !(key === zone.key && i === index) && n === value))
  if (duplicate) {
    errors.value = ['号码 ' + value + ' 已在' + (zone.group === 'main' ? mainLabel.value : blueLabel.value) + '区重复']
    input.value = ''
    slots[zone.key][index] = null
    updateValue()
    return
  }
  errors.value = []
  updateValue()
}

const addSlot = (zone: { key: ZoneKey; max: number }) => {
  if (slots[zone.key].length >= zone.max) {
    errors.value = ['该区域最多 ' + zone.max + ' 个号码']
    return
  }
  slots[zone.key].push(null)
}

const removeSlot = (zone: { key: ZoneKey; min: number }) => {
  if (slots[zone.key].length <= zone.min) return
  const lastNull = slots[zone.key].map((n, i) => n === null ? i : -1).filter(i => i >= 0).pop()
  if (lastNull !== undefined) slots[zone.key].splice(lastNull, 1)
  else slots[zone.key].pop()
  updateValue()
}

const clearAll = () => {
  errors.value = []
  Object.keys(slots).forEach(key => { slots[key as ZoneKey] = slots[key as ZoneKey].map(() => null) })
  updateValue()
}

const padded = (value: SlotValue) => value === null ? '' : String(value).padStart(2, '0')
const colorClass = (color: 'amber' | 'red' | 'blue') => color === 'amber'
  ? 'border-amber-300 bg-amber-50 text-amber-700 focus:border-amber-500'
  : color === 'blue'
    ? 'border-blue-200 bg-blue-50 text-blue-600 focus:border-blue-400'
    : 'border-red-200 bg-red-50 text-red-600 focus:border-red-400'
</script>

<template>
  <div class="space-y-4">
    <div v-if="hasAnyValue" class="flex justify-end">
      <button type="button" @click="clearAll" class="text-xs text-slate-400 hover:text-red-500 cursor-pointer">清空号码</button>
    </div>

    <div v-if="errors.length" class="px-3 py-2 bg-red-50 border border-red-200 rounded-lg text-sm text-red-600">{{ errors[0] }}</div>

    <div v-for="zone in zoneDefs" :key="zone.key" class="space-y-2">
      <div class="flex items-center justify-between gap-2">
        <label class="text-sm font-medium text-slate-600">
          {{ zone.label }}
          <span class="text-slate-400 ml-1">({{ zone.group === 'main' ? mainMin : blueMin }}-{{ zone.group === 'main' ? mainMax : blueMax }})</span>
        </label>
        <div class="flex items-center gap-1">
          <button type="button" :data-zone-remove="zone.key" @click="removeSlot(zone)" :disabled="slots[zone.key].length <= zone.min" class="w-7 h-7 rounded-md bg-slate-100 text-slate-500 hover:bg-slate-200 disabled:opacity-30 cursor-pointer">−</button>
          <span class="text-xs text-slate-400 w-7 text-center">{{ slots[zone.key].length }}</span>
          <button type="button" :data-zone-add="zone.key" @click="addSlot(zone)" :disabled="slots[zone.key].length >= zone.max" class="w-7 h-7 rounded-md bg-slate-100 text-slate-500 hover:bg-slate-200 disabled:opacity-30 cursor-pointer">+</button>
        </div>
      </div>
      <div class="flex flex-wrap gap-2">
        <input
          v-for="(num, index) in slots[zone.key]"
          :key="zone.key + '-' + index"
          :data-zone="zone.key"
          type="text"
          inputmode="numeric"
          pattern="[0-9]*"
          :value="padded(num)"
          placeholder="--"
          @input="onInput(zone, index, $event)"
          @blur="onBlur(zone, index, $event)"
          :class="['w-14 h-11 text-center text-sm font-bold rounded-xl border-2 focus:outline-none transition-all', colorClass(zone.color)]"
        />
      </div>
    </div>

    <div class="rounded-lg bg-amber-50 border border-amber-200 px-3 py-2 text-xs text-amber-700 leading-relaxed">
      {{ isSSQ ? '双色球胆拖：红胆 1-5 个，胆码+拖码至少 7 个；蓝球 1 个或多个。' : isDLT ? '大乐透胆拖：前胆 1-4 个且胆+拖至少 6 个；后胆 0-1 个且胆+拖至少 3 个。' : '七乐彩胆拖：胆码 1-6 个，胆码+拖码至少 8 个。' }}
    </div>

    <div class="flex items-center gap-3 px-3 py-2 bg-amber-50 border border-amber-200 rounded-xl">
      <span class="text-amber-700 text-sm font-medium">胆拖投注</span>
      <span class="text-amber-300">|</span>
      <span class="text-amber-800 text-sm">共 <strong>{{ betCount }}</strong> 注</span>
      <span v-if="betCount === 0" class="text-red-500 text-xs">号码数量或胆拖组合不符合规则</span>
    </div>

    <div v-if="modelValue" class="p-3 bg-slate-50 rounded-lg">
      <span class="text-xs text-slate-400">号码预览：</span>
      <span class="text-xs text-slate-600 ml-2 font-mono break-all">{{ modelValue }}</span>
    </div>
  </div>
</template>
