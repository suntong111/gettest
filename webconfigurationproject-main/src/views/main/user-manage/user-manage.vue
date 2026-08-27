<template>
  <div>
    <crud
      title="用户管理"
      :columns="columnsConfig"
      :addFormConfig="addFormConfig"
      :editFormConfig="editFormConfig"
      :apis="apis"
      :pageName="pageName"
    >
      <template #headerExtra>
        <el-button type="primary" plain @click="openRoleManage"
          >角色管理</el-button
        >
      </template>
    </crud>
    <role-manage ref="roleManageRef" @success="getRoleList" />
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import crud from '@/components/crud/src/crud.vue'
import { columnsConfig } from './config/columns.config'
import { addFormConfig, editFormConfig } from './config/form.config'
import RoleManage from './cpns/role-manage/role-manage.vue'

import {
  list,
  edit,
  add,
  remove,
  roleListRequest
} from '@/api/main/user-manage/user-manage'
import { useStore } from '@/store'

const apis = {
  list,
  add,
  edit,
  remove
}

const pageName = 'user'

//获取角色数据
const roleList = ref([])
const getRoleList = async () => {
  const params = {
    page: 1,
    pageSize: 999
  }
  const res = await roleListRequest(params)
  roleList.value = res.roleList ?? []
}
getRoleList()
addFormConfig[3].options = roleList
editFormConfig[2].options = roleList

const roleManageRef = ref()
const openRoleManage = () => {
  roleManageRef.value.visible = true
}

const store = useStore()
store.getRightList()
</script>
