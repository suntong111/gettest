<template>
  <div id="styleForm">
    <el-form
      :model="curComponent.styleInfo"
      label-position="left"
      :label-width="80"
    >
      <template v-for="(item, key) in curComponent.styleInfo" :key="key">
        <el-form-item
          v-if="commonStyleConfig[key]"
          :label="commonStyleConfig[key].label"
        >
          <InputPx
            v-if="commonStyleConfig[key].formType === 'inputPx'"
            v-model="curComponent.styleInfo[key]"
            :placeholder="commonStyleConfig[key].placeholder"
          >
          </InputPx>
          <el-input-number
            v-if="commonStyleConfig[key].formType === 'inputNumber'"
            v-model="curComponent.styleInfo[key]"
            :placeholder="commonStyleConfig[key].placeholder"
          >
          </el-input-number>
          <el-input
            v-if="commonStyleConfig[key].formType === 'input'"
            v-model="curComponent.styleInfo[key]"
            :placeholder="commonStyleConfig[key].placeholder"
          >
          </el-input>
          <el-input
            v-if="commonStyleConfig[key].formType === 'textarea'"
            v-model="curComponent.styleInfo[key]"
            :placeholder="commonStyleConfig[key].placeholder"
            type="textarea"
          >
          </el-input>
          <el-select
            v-if="commonStyleConfig[key].formType === 'select'"
            v-model="curComponent.styleInfo[key]"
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
            v-model="curComponent.styleInfo[key]"
          />
        </el-form-item>
      </template>
    </el-form>
  </div>
</template>

<script>
import commonStyleConfig from '@/views/edit/config/style'
import InputPx from '../../childComps/inputPx'
export default {
  name: 'StyleForm',
  components: {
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
    curComponent: {
      type: Object
    }
  },
  methods: {
    handleUploadicon() {},
    handleFormatError1() {}
  }
}
</script>

<style scoped></style>
