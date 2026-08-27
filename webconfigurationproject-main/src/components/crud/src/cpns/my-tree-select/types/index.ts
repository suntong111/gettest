export interface IItem {
  value: string
  label: string
  parentId: string
  children?: IItem[]
}
export type IMap = {
  [propName: string]: IItem
}
