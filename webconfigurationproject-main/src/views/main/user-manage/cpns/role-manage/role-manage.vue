<template>
  <el-drawer
    v-model="visible"
    title="角色管理"
    direction="rtl"
    size="50%"
    destroy-on-close
  >
    <template #default>
      <role-manage-cpn @success="emit('success')" />
    </template>
  </el-drawer>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import RoleManageCpn from './cpns/role-manage-cpn.vue'

const emit = defineEmits(['success'])
const visible = ref(false)

defineExpose({
  visible
})
</script>
