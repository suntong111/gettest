<template>
  <el-tree-select
    class="my-tree-select"
    node-key="value"
    :model-value="modelValue"
    :data="data"
    :placeholder="placeholder"
    :render-after-expand="false"
    :props="props"
    multiple
    collapse-tags
    collapse-tags-tooltip
    show-checkbox
    check-strictly
    :clearable="clearable"
    @check="handleCheckChange"
    @clear="clear"
    @remove-tag="removeTag"
  />
</template>

<script lang="ts">
// 该组件为解决在el-tree-select中父节点不是有效节点的问题而创建
import { defineComponent, PropType } from 'vue'

export default defineComponent({
  props: {
    placeholder: {
      type: String,
      default: '请选择'
    },
    modelValue: {
      type: Array as PropType<string[]>,
      default: () => []
    },
    data: {
      type: Array,
      required: true
    },
    clearable: {
      type: Boolean,
      default: false
    },
    props: {
      type: Object,
      default: () => ({ label: 'label', value: 'value', children: 'children' })
    }
  },
  emits: ['update:modelValue'],
  setup(props, { emit }) {
    const treeSelectProps = {
      label: 'label',
      value: 'value',
      children: 'children',
      ...props.props
    }

    //获取树结构所有节点的value
    const getAllNodeValues = (tree: any[]): any[] => {
      const values: any[] = []
      function traverse(nodes: any[]) {
        for (const node of nodes) {
          const nodeVal = node[treeSelectProps.value]
          const nodeChildren = node[treeSelectProps.children]
          values.push(nodeVal)
          if (nodeChildren && nodeChildren.length > 0) {
            traverse(node.children)
          }
        }
      }
      traverse(tree)
      return values
    }

    const handleCheckChange = (nodeData: any) => {
      const nodeDataVal = nodeData[treeSelectProps.value]
      const nodeDataChildren = nodeData[treeSelectProps.children]
      // 判断被点击节点是否是已选中状态
      const isSelected = props.modelValue.includes(nodeDataVal)
      const childrenNodeValues =
        nodeDataChildren && nodeDataChildren.length > 0
          ? getAllNodeValues(nodeDataChildren)
          : []
      if (isSelected) {
        // 取消该节点自身以及其所有子节点的选中状态
        const setData = new Set([nodeDataVal, ...childrenNodeValues])
        const newModelValue = props.modelValue.filter(
          (item: any) => !setData.has(item)
        )
        emit('update:modelValue', newModelValue)
      } else {
        // 选中该节点自身以及其所有的子节点
        const mergedSet = new Set([
          ...props.modelValue,
          nodeDataVal,
          ...childrenNodeValues
        ])
        const newModelValue = [...mergedSet]
        emit('update:modelValue', newModelValue)
      }
    }

    const clear = () => {
      emit('update:modelValue', [])
    }
    const removeTag = (val: any) => {
      const newModelValue = props.modelValue.filter((item: any) => item !== val)
      emit('update:modelValue', newModelValue)
    }

    return {
      handleCheckChange,
      clear,
      removeTag
    }
  }
})
</script>
