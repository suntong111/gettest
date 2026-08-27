<template>
  <el-form
    :label-width="labelWidth"
    :model="formData"
    ref="formRef"
    :rules="rules"
    :inline="inline"
  >
    <template v-for="item in formItems" :key="item.label">
      <el-form-item
        :prop="item.field"
        v-if="
          item.isShow === undefined
            ? true
            : typeof item.isShow === 'function'
            ? item.isShow(formData)
            : item.isShow
        "
      >
        <template #label>
          <div class="label">
            {{ item.label }}
            <el-tooltip v-if="item.tooltip" :content="item.tooltip">
              <my-icon class="label-tooltip" type="QuestionFilled" />
            </el-tooltip>
          </div>
        </template>
        <el-input
          v-if="item.type === 'input'"
          :placeholder="item.placeholder"
          :suffixIcon="item.suffixIcon"
          :maxlength="item.maxlength"
          v-model="formData[`${item.field}`]"
          @update:modelValue="change"
          :disabled="item.disabled ?? false"
        />
        <el-input
          v-if="item.type === 'password'"
          type="password"
          :show-password="item.showPassword"
          :placeholder="item.placeholder"
          :suffixIcon="item.suffixIcon"
          :maxlength="item.maxlength"
          v-model="formData[`${item.field}`]"
          @update:modelValue="change"
        />
        <el-input
          v-if="item.type === 'textarea'"
          type="textarea"
          :placeholder="item.placeholder"
          :maxlength="item.maxlength"
          v-model="formData[`${item.field}`]"
          @update:modelValue="change"
        />
        <el-input-number
          v-if="item.type === 'inputNumber'"
          title=""
          v-model="formData[`${item.field}`]"
          @update:modelValue="change"
          :min="item.min"
          :max="item.max"
          :placeholder="item.placeholder"
          :precision="item.precision"
          :step="item.step"
          :disabled="item.disabled"
        />
        <el-autocomplete
          v-if="item.type === 'autocomplete'"
          v-model="formData[`${item.field}`]"
          @update:modelValue="change"
          :value-key="item.valueKey"
          :fetch-suggestions="item.fetchSuggestions"
          :placeholder="item.placeholder"
        />
        <el-switch
          v-if="item.type === 'switch'"
          v-model="formData[`${item.field}`]"
          @update:modelValue="change"
          :active-value="item.activeValue ?? true"
          :inactive-value="item.inactiveValue ?? false"
          @change="item.change"
        />
        <el-select
          v-if="item.type === 'select'"
          :placeholder="item.placeholder"
          :disabled="item.disabled ?? false"
          v-model="formData[`${item.field}`]"
          @update:modelValue="change"
          :multiple="item.multiple ?? false"
          :clearable="item.clearable ?? false"
          :filterable="item.filterable ?? false"
          @change="item.change"
        >
          <template
            v-for="(option, index) in typeof item.options === 'function'
              ? item.options()
              : item.options"
            :key="index"
          >
            <template v-if="option.children">
              <el-option-group :label="option.label">
                <el-option
                  v-for="i in option.children"
                  :key="i.label"
                  :label="i[item.optionLabel] ?? i['label']"
                  :value="i[item.optionValue] ?? i['value']"
                ></el-option>
              </el-option-group>
            </template>
            <template v-else>
              <el-option
                :label="option[item.optionLabel] ?? option['label']"
                :value="option[item.optionValue] ?? option['value']"
              ></el-option>
            </template>
          </template>
        </el-select>
        <el-radio-group
          v-if="item.type === 'radio'"
          v-model="formData[`${item.field}`]"
          @update:modelValue="change"
        >
          <el-radio
            v-for="(option, index) in item.options"
            :key="index"
            :value="option[item.optionValue] ?? option['value']"
          >
            {{ option[item.optionLabel] ?? option['label'] }}
          </el-radio>
        </el-radio-group>
        <el-checkbox-group
          v-if="item.type === 'checkbox'"
          v-model="formData[`${item.field}`]"
          @update:modelValue="change"
        >
          <el-checkbox
            v-for="(option, index) in typeof item.options === 'function'
              ? item.options()
              : item.options"
            :key="index"
            :value="option[item.optionValue] ?? option['value']"
          >
            {{ option[item.optionLabel] ?? option['label'] }}
          </el-checkbox>
        </el-checkbox-group>
        <el-date-picker
          v-if="item.type === 'datepicker'"
          :type="item.elType ?? 'datetime'"
          v-model="formData[`${item.field}`]"
          @update:modelValue="change"
          :value-format="item.valueFormat ?? 'YYYY-MM-DD HH:mm:ss'"
          :placeholder="item.placeholder"
          :clearable="item.clearable ?? false"
          :editable="item.editable ?? true"
          @change="item.change"
          @calendar-change="item.calendarChange"
          :disabled="item.disabled ?? false"
        ></el-date-picker>
        <el-time-picker
          v-if="item.type === 'timepicker'"
          :is-range="item.isRange"
          v-model="formData[`${item.field}`]"
          @update:modelValue="change"
          value-format="HH:mm:ss"
          :placeholder="item.placeholder"
          :clearable="item.clearable ?? false"
        ></el-time-picker>
        <el-tree-select
          v-if="item.type === 'tree-select'"
          :value-key="item.valueKey"
          v-model="formData[`${item.field}`]"
          @update:modelValue="change"
          :data="typeof item.data === 'function' ? item.data() : item.data"
          :props="item.props"
          :render-after-expand="false"
          :check-strictly="item.checkStrictly"
          :placeholder="item.placeholder"
          :clearable="item.clearable ?? false"
          @node-click="item.nodeClick"
          :multiple="item.multiple ?? false"
        />
        <my-tree-select
          v-if="item.type === 'my-tree-select'"
          :placeholder="item.placeholder"
          v-model="formData[`${item.field}`]"
          @update:modelValue="change"
          :data="typeof item.data === 'function' ? item.data() : item.data"
          :clearable="item.clearable ?? false"
          :props="item.props"
        />
        <video-player
          v-if="item.type === 'video-player'"
          :width="item.width"
          :height="item.height"
          v-model="formData[`${item.field}`]"
          @update:modelValue="change"
          :ref="item.ref"
          :limit="item.limit ?? 1"
          :draw-icon="true"
          :close-icon="false"
        >
        </video-player>
        <form-values
          v-if="item.type === 'form-values'"
          v-model="formData[`${item.field}`]"
          @update:modelValue="change"
          :type="item.elType"
        ></form-values>
        <img-draw
          v-if="item.type === 'img-draw'"
          :width="item.width"
          :height="item.height"
          v-model="formData[`${item.field}`]"
          @update:modelValue="change"
          :limit="item.limit ?? 1"
          :draw-icon="true"
          :src="item.src"
        >
        </img-draw>
        <my-upload
          v-if="item.type === 'upload'"
          v-model="formData[`${item.field}`]"
          @update:modelValue="change"
          :action="item.action"
          :name="item.name ?? 'file'"
          :limit="item.limit"
          :disabled="item.disabled ?? false"
          @change="item.change"
          :before-upload="item.beforeUpload"
          :max-size="item.maxSize"
          :img-base-url="item.imgBaseUrl"
        >
        </my-upload>
      </el-form-item>
    </template>
    <el-form-item class="form-item-footer" :label-width="inline ? '0px' : ''">
      <slot name="footer"></slot>
    </el-form-item>
  </el-form>
</template>

<script lang="ts">
import { FormInstance } from 'element-plus'
import { computed, defineComponent, PropType, ref, watch } from 'vue'
import { IFormItem } from '../types'
import FormValues from '../../form-values'
import VideoPlayer from '../../video-player'
import ImgDraw from '../../img-draw'
import MyUpload from '../../my-upload'
import MyTreeSelect from '../../my-tree-select'

export default defineComponent({
  name: 'MyForm',
  components: { FormValues, VideoPlayer, ImgDraw, MyUpload, MyTreeSelect },
  props: {
    modelValue: {
      type: Object,
      require: true
    },
    formItems: {
      type: Array as PropType<IFormItem[]>,
      default: () => []
    },
    labelWidth: {
      type: String,
      default: '80px'
    },
    inline: {
      type: Boolean,
      default: false
    }
  },
  emits: ['update:modelValue', 'confirm'],
  setup(props, { emit }) {
    const formData = ref({ ...props.modelValue })
    watch(
      () => props.modelValue,
      (newVal: any) => {
        formData.value = newVal
      },
      {
        deep: true
      }
    )
    const change = () => {
      emit('update:modelValue', formData.value)
    }

    const formRef = ref<FormInstance>()

    const rules = computed(() => {
      const rulesData: any = {}
      props.formItems.forEach((item) => {
        if (item.rules) {
          rulesData[item.field] = item.rules
        } else {
          rulesData[item.field] = []
        }
      })
      return rulesData
    })

    return {
      formData,
      formRef,
      rules,
      change
    }
  }
})
</script>
<style scoped lang="less">
.label {
  display: flex;
  align-items: center;
  .label-tooltip {
    margin-left: 4px;
  }
}
.form-item-footer {
  margin-bottom: 0px;
}
.el-form--inline .form-item-footer {
  margin-bottom: 18px;
}
</style>
