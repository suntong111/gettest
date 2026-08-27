export function useExport() {
  const exportExcel = async (api: any, params: any = {}, name = '数据') => {
    const response = await api(params)
    const blob = new Blob([response])
    const link = document.createElement('a')
    link.style.display = 'none'
    link.href = URL.createObjectURL(blob)
    link.setAttribute('download', `${name}.xlsx`)
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
  }
  const exportPdf = async (api: any, params: any = {}, name = '数据') => {
    const response = await api(params)
    const blob = new Blob([response])
    const link = document.createElement('a')
    link.style.display = 'none'
    link.href = URL.createObjectURL(blob)
    link.setAttribute('download', `${name}.pdf`)
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
  }
  return { exportExcel, exportPdf }
}
