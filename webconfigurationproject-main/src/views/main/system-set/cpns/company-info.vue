<template>
  <div class="company-info">
    <el-form :label-width="180" :model="formData">
      <el-form-item label="企业名称">
        <el-input
          class="input"
          placeholder="请输入企业名称"
          v-model="formData.name"
        />
      </el-form-item>
      <el-form-item label="地址">
        <el-input
          class="input"
          placeholder="请输入地址"
          v-model="formData.address"
        />
      </el-form-item>
      <el-form-item label="统一社会信用代码">
        <el-input
          class="input"
          placeholder="请输入统一社会信用代码"
          v-model="formData.code"
        />
      </el-form-item>
      <el-form-item label="负责人">
        <el-input
          class="input"
          placeholder="请输入负责人姓名"
          v-model="formData.person"
        />
      </el-form-item>
      <el-form-item label="企业概况">
        <el-input
          class="textarea"
          type="textarea"
          :rows="4"
          placeholder="请输入企业概况"
          v-model="formData.overview"
        />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="submit">确定</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script lang="ts" setup>
import { reactive } from 'vue'
import {
  getCompanyInfo,
  saveCompanyInfo
} from '@/api/main/system-set/company-info'
import { ElMessage } from 'element-plus'

const formData = reactive({
  name: '',
  address: '',
  code: '',
  person: '',
  overview: ''
})

const getData = async () => {
  const res = await getCompanyInfo()
  if (res) {
    formData.name = res.name ?? ''
    formData.address = res.address ?? ''
    formData.code = res.code ?? ''
    formData.person = res.person ?? ''
    formData.overview = res.overview ?? ''
  }
}
getData()

const submit = async () => {
  await saveCompanyInfo({ ...formData })
  ElMessage.success('修改成功')
  getData()
}
</script>

<style lang="less" scoped>
.company-info {
  .input {
    width: 340px;
  }
  .textarea {
    width: 500px;
  }
}
</style>
