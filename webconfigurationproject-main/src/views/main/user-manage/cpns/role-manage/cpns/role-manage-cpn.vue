<template>
  <crud
    :columns="roleColumnsConfig"
    :addFormConfig="roleAddFormConfig"
    :apis="apis"
    :pageName="pageName"
    title="角色列表"
    @add-success="success"
    @update-success="success"
    @delete-success="success"
  ></crud>
</template>

<script lang="ts" setup>
import crud from '@/components/crud/src/crud.vue'
import {
  roleListRequest as list,
  addRoleRequest as add,
  editRoleRequest as edit,
  removeRoleRequest as remove
} from '@/api/main/user-manage/user-manage'
import { roleAddFormConfig } from '../../../config/form.config'
import { roleColumnsConfig } from '../../../config/columns.config'

const emit = defineEmits(['success'])

const apis = {
  list,
  add,
  edit,
  remove
}

const pageName = 'role'

const success = () => {
  emit('success')
}
</script>

<style scoped></style>
