<template>
  <div id="pageConfig">
    <el-form :model="pageData" label-position="left" :label-width="100">
      <el-form-item label="标题">
        <el-input v-model="pageData.title" placeholder="请输入"></el-input>
      </el-form-item>
      <el-form-item label="副标题">
        <el-input v-model="pageData.subTitle" placeholder="请输入"></el-input>
      </el-form-item>
      <el-form-item label="禁止拖动">
        <el-switch v-model="pageData.disableDragZoom" />
      </el-form-item>
      <el-form-item label="报警自动播放">
        <el-switch v-model="pageData.cameraAlarmAutoPlay" />
      </el-form-item>
      <template v-for="(value, key) in pageData.commonStyle" :key="key">
        <el-form-item
          v-if="commonStyleConfig[key]"
          :label="commonStyleConfig[key].label"
        >
          <InputPx
            v-if="commonStyleConfig[key].formType === 'inputPx'"
            v-model="pageData.commonStyle[key]"
            :placeholder="commonStyleConfig[key].placeholder"
          >
          </InputPx>
          <el-input
            v-if="commonStyleConfig[key].formType === 'input'"
            v-model="pageData.commonStyle[key]"
            :placeholder="commonStyleConfig[key].placeholder"
          >
          </el-input>
          <el-input
            v-if="commonStyleConfig[key].formType === 'textarea'"
            v-model="pageData.commonStyle[key]"
            :placeholder="commonStyleConfig[key].placeholder"
            type="textarea"
          >
          </el-input>
          <el-select
            v-if="commonStyleConfig[key].formType === 'select'"
            v-model="pageData.commonStyle[key]"
          >
            <el-option
              v-for="i in commonStyleConfig[key].valueMap"
              :key="i.value"
              :label="i.desc"
              :value="i.value"
            ></el-option>
          </el-select>
          <el-color-picker
            v-if="commonStyleConfig[key].formType === 'color'"
            v-model="pageData.commonStyle[key]"
          />
          <UploadAndInput
            v-if="commonStyleConfig[key].formType === 'uploadAndInput'"
            v-model="pageData.commonStyle[key]"
          >
          </UploadAndInput>
        </el-form-item>
      </template>
    </el-form>
  </div>
</template>

<script>
import commonStyleConfig from '@/views/edit/config/style'
import UploadAndInput from './childComps/uploadAndInput'
import InputPx from './childComps/inputPx'
export default {
  name: 'PageConfig',
  components: {
    UploadAndInput,
    InputPx
  },
  data() {
    return {
      commonStyleConfig,
      addView: '',
      imgShow: ''
    }
  },
  props: {
    pageData: {
      type: Object
    }
  },
  methods: {}
}
</script>
