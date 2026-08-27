export interface Axis {
  clientX: number
  clientY: number
}

export interface ContextmenuItem {
  text?: string
  subText?: string
  divider?: boolean
  disable?: boolean
  hide?: boolean
  children?: ContextmenuItem[]
  handler?: (el: HTMLElement, position: Axis) => void
}
