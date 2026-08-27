<style lang="less">
.form-values {
  width: 100%;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  .action {
    display: flex;
    align-items: center;
  }
  .mr {
    margin-right: 10px;
  }
  .mb {
    margin-bottom: 5px;
  }
  .el-form-item {
    margin-bottom: 18px !important;
  }
}
</style>

<template>
  <div class="form-values">
    <el-tag
      class="mr mb"
      size="large"
      closable
      v-for="(item, index) in modelValue"
      :key="index"
      @close="remove(index)"
      >{{ item }}
    </el-tag>
    <div class="action mb">
      <el-button icon="Plus" @click="open"></el-button>
    </div>
    <el-dialog :title="title" v-model="visible" width="30%" @close="close">
      <el-form
        ref="formRef"
        :rules="rules"
        :model="formData"
        label-position="right"
        label-width="100px"
      >
        <el-form-item prop="data" label="内容" v-if="type === 'input'">
          <el-input placeholder="请输入" v-model="formData.data" />
        </el-form-item>
        <el-form-item prop="data" label="时间段" v-if="type === 'time-picker'">
          <el-time-picker
            ref="timePicker"
            v-model="formData.data"
            is-range
            value-format="HH:mm:ss"
          />
        </el-form-item>
        <template v-if="type === 'time-picker-and-number'">
          <el-form-item prop="timePickerVal" label="时间段">
            <el-time-picker
              ref="timePicker"
              v-model="formData.timePickerVal"
              is-range
              value-format="HH:mm:ss"
            />
          </el-form-item>
          <el-form-item prop="numberVal" label="时长(分钟)">
            <el-input-number
              placeholder="请输入"
              v-model="formData.numberVal"
              :min="1"
            />
          </el-form-item>
        </template>
      </el-form>
      <template #footer>
        <el-button @click="close"> 取消 </el-button>
        <el-button type="primary" @click="confirm"> 确定 </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'
import { defineComponent, ref } from 'vue'

export default defineComponent({
  name: 'FormValues',
  props: {
    modelValue: {
      type: Array
    },
    title: {
      type: String,
      default: '新增'
    },
    type: {
      type: String,
      require: true
    }
  },
  emits: ['update:modelValue', 'add', 'remove'],
  setup(props, { emit }) {
    const formData = ref<any>({
      data: undefined,
      timePickerVal: undefined,
      numberVal: undefined
    })

    const visible = ref(false)
    const formRef = ref()
    const rules = {
      data: [{ required: true, message: '内容不能为空', trigger: 'blur' }],
      timePickerVal: [
        { required: true, message: '时间段不能为空', trigger: 'blur' }
      ],
      numberVal: [{ required: true, message: '时长不能为空', trigger: 'blur' }]
    }

    const open = () => {
      visible.value = true
    }
    const close = () => {
      visible.value = false
    }

    const add = (val: string) => {
      if (props.modelValue?.includes(val)) {
        ElMessage.warning('内容已存在')
        return
      } else {
        emit('add', val)
        emit('update:modelValue', [...(props.modelValue ?? []), val])
        close()
        formRef.value.resetFields()
      }
    }

    const confirm = () => {
      formRef.value.validate((valid: boolean) => {
        if (valid) {
          let val = ''
          switch (props.type) {
            case 'time-picker': {
              val = `${formData.value.data[0]}~${formData.value.data[1]}`
              break
            }
            case 'time-picker-and-number': {
              val = `${formData.value.timePickerVal[0]}~${formData.value.timePickerVal[1]}~${formData.value.numberVal}`
              break
            }
            default: {
              val = formData.value.data
              break
            }
          }
          add(val)
        }
      })
    }

    const remove = (index: number) => {
      ElMessageBox.confirm('', '确定删除该内容？', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      })
        .then(() => {
          emit('remove', index)
          const values = props.modelValue?.filter((item, i) => i !== index)
          emit('update:modelValue', values)
        })
        .catch(() => {
          //点击取消
        })
    }
    return {
      formData,
      open,
      close,
      visible,
      confirm,
      remove,
      formRef,
      rules
    }
  }
})
</script>
