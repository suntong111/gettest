export function usePageSearch() {
  const blackList = [null, undefined, '']
  const getSearchParams = (searchData: any) => {
    const searchParams: any = {}
    for (const key in searchData) {
      const value = searchData[key]
      if (!blackList.includes(value)) {
        searchParams[key] = value
      }
    }
    return searchParams
  }
  return {
    getSearchParams
  }
}
