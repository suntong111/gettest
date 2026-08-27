<style scoped lang="less"></style>

<template>
  <div id="baseForm">
    <el-form
      :model="curComponent.configMap"
      label-position="left"
      :label-width="90"
    >
      <div v-for="(item, key) in curComponent.configMap" :key="key">
        <el-form-item
          :label="item.label"
          v-if="!item.when || item.when(curComponent.configMap)"
        >
          <el-input
            v-if="item.formType === 'input'"
            v-model="item.value"
            :placeholder="item.placeholder"
          >
          </el-input>
          <el-input
            v-if="item.formType === 'textarea'"
            v-model="item.value"
            :placeholder="item.placeholder"
            type="textarea"
          >
          </el-input>
          <el-input-number
            v-if="item.formType === 'inputNumber'"
            :min="item.min ?? 0"
            v-model="item.value"
          >
          </el-input-number>
          <el-select
            v-if="item.formType === 'select'"
            v-model="item.value"
            :multiple="item.multiple"
          >
            <el-option
              v-for="i in item.valueMap"
              :key="i.value"
              :label="i.desc"
              :value="i.value"
            ></el-option>
          </el-select>
          <el-tree-select
            v-if="item.formType === 'treeSelect'"
            v-model="item.value"
            :value-key="item.valueKey"
            :data="item.data"
            :props="item.props"
            :render-after-expand="false"
            :check-strictly="item.checkStrictly"
            :placeholder="item.placeholder"
            :clearable="item.clearable ?? false"
            :multiple="item.multiple ?? false"
            :showCheckbox="item.multiple ?? false"
          />
          <el-switch v-if="item.formType === 'switch'" v-model="item.value" />
          <el-upload
            v-if="item.formType === 'upload'"
            action=""
            :show-file-list="false"
            :before-upload="handleUploadicon"
            :on-error="handleFormatError1"
            drag
            style="display: inline-block; width: 58px"
          >
            <div style="width: 58px; height: 58px; line-height: 58px">
              <el-icon size="20" v-if="!imgShow"><Camera /></el-icon>
              <img
                :src="picUrl + addView.imgUrl"
                alt=""
                v-if="imgShow"
                style="width: 58px; height: 58px"
              />
            </div>
            <el-input v-model="addView.imgUrl" style="display: none"></el-input>
          </el-upload>
          <el-radio-group v-if="item.formType === 'radio'" v-model="item.value">
            <el-radio
              v-for="i in item.valueMap"
              :key="i.value"
              :label="i.value"
            >
              {{ i.desc }}
            </el-radio>
          </el-radio-group>
          <el-color-picker
            v-if="item.formType === 'color'"
            v-model="item.value"
            show-alpha
          />
          <ArrayData
            v-if="item.formType === 'arrayData'"
            v-model="item.value"
            :componentName="curComponent.name"
          ></ArrayData>
          <CommonChartData
            v-if="item.formType === 'commonChartData'"
            v-model="item.value"
          ></CommonChartData>
          <UploadAndInput
            v-if="item.formType === 'uploadAndInput'"
            v-model="item.value"
          >
          </UploadAndInput>
        </el-form-item>
      </div>
    </el-form>
    <NoData :value="!curComponent.configMap"></NoData>
  </div>
</template>

<script>
import ArrayData from './childComps/ArrayData'
import CommonChartData from './childComps/commonChartData.vue'
import NoData from '../noData'
import UploadAndInput from '../../../childComps/uploadAndInput'
import { Camera } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
export default {
  name: 'BaseForm',
  components: {
    ArrayData,
    NoData,
    CommonChartData,
    UploadAndInput,
    Camera
  },
  data() {
    return {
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
    handleFormatError1() {
      ElMessage.error('文件格式不正确，请上传 jpg/jpeg/png/gif 格式的图片')
    }
  }
}
</script>
