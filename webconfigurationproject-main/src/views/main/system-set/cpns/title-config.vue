<template>
  <div class="title-config">
    <el-form :label-width="170">
      <el-form-item
        v-for="item in formData"
        :key="item.uuid"
        :label="item.screenType"
      >
        <el-input
          class="input"
          placeholder="请输入"
          v-model="item.content"
        ></el-input>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="submit">确定</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { list, edit } from '@/api/main/system-set/title-config'
import { ElMessage } from 'element-plus'
import { ITitle } from '@/api/main/system-set/type'

const formData = ref<ITitle[]>([])

//获取设置
const getData = async () => {
  const { titleList } = await list()
  formData.value = titleList
}
getData()

//提交
const submit = () => {
  const all = formData.value.map((item: any) => {
    return edit(item)
  })
  Promise.all(all).then(() => {
    ElMessage.success('修改成功')
    getData()
  })
}
</script>

<style lang="less" scoped>
.title-config {
  .input {
    width: 300px;
  }
}
</style>
