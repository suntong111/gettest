<style lang="less" scoped></style>

<template>
  <el-input-number
    :placeholder="placeholder"
    v-model="inputValue"
    @change="changeValue"
  ></el-input-number>
</template>

<script setup>
import { ref, computed } from 'vue'

const props = defineProps({
  modelValue: String,
  placeholder: String
})

const emit = defineEmits(['update:modelValue'])

const inputValue = computed(() => {
  return Number(props.modelValue.slice(0, -2))
})

const changeValue = (val) => {
  val = val + 'px'
  emit('update:modelValue', val)
}
</script>
