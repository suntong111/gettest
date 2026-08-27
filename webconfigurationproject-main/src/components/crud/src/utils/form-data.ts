export function formConfigToData(formItems: any) {
  const formData: any = {}
  formItems.forEach((item: any) => {
    formData[item.field] = undefined
  })
  return formData
}
