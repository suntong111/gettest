<script lang="ts">
import { defineComponent, h } from 'vue'

export default defineComponent({
  props: {
    row: Object,
    render: Function,
    index: Number,
    column: {
      type: Object,
      default: null
    }
  },
  render: (props: any) => {
    const params = {
      row: props.row,
      index: props.index
    }
    //if (data.props.column) params.column = data.props.column
    return props.render(h, params)
  }
})
</script>

<style scoped></style>
