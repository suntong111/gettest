//当前地址下menu
export function pathToMenu(userRightsTree: any[], path: string): any {
  path = path.split('/').slice(0, 3).join('/')
  for (const right of userRightsTree) {
    if (path === right.url) {
      return right.children
    }
  }
}
//当前地址对应的权限menu
export function pathToRight(userRights: any[], path: string): any {
  path = path.split('/').slice(0, 4).join('/')
  for (const right of userRights) {
    if (path === right.url) {
      return right
    }
  }
}

//menu默认选中第一项
export function menuDefaultActive(userRights: any[], path: string) {
  const right = pathToRight(userRights, path)
  //console.log(right)
  if (right.children.length > 0) {
    if (right.children[0].children.length > 0) {
      //存在第三级，那么默认打开第三级
      return right.children[0].children[0].url
    } else {
      //不存在第三级，那么默认打开第二级
      return right.children[0].url
    }
  } else {
    //不存在任何二级
    return '/notFound'
  }
}

//扁平结构转为树结构
export function listToTree(list: any[], id = 'rightId', pid = 'parentId') {
  const menuMap: any = {}
  const result: any[] = []
  const newList = list.map((item) => ({ ...item })) // 创建新的列表，不修改原list
  newList.forEach((item) => {
    menuMap[item[id]] = item
    if (!menuMap[item[id]].children) {
      menuMap[item[id]].children = []
    }
  })
  newList.forEach((item) => {
    if (menuMap[item[pid]]) {
      menuMap[item[pid]].children?.push(item)
    } else {
      result.push(item)
    }
  })
  return result
}

//树结构转为扁平结构
export function treeToList(tree: any[]) {
  const newArr: any[] = [] //申请新数组
  tree.forEach((i: any) => {
    if (i.children) {
      newArr.push(...treeToList(i.children))
      //递归，调用flat方法，并将返回结果push到新数组
      //delete i.children //删除原有的childrens属性
    }
    newArr.push({ ...i }) //三个点，展开对象，push新对象
  })
  return newArr
}

//扁平结构转为适合el-tree-select结构
export function listToTreeSelect(
  list: any[],
  value = 'value',
  label = 'label',
  parentId = 'parentId'
) {
  const res: any[] = []
  list.forEach((item: any) => {
    res.push({
      value: item[value],
      label: item[label],
      parentId: item[parentId],
      ...item
    })
  })
  return listToTree(res, 'value', 'parentId')
}

//扁平结构中寻找某个节点的完整路径
export function listFindParentValue(
  data: any[],
  value: string,
  valueName: string,
  idName = 'id',
  pidName = 'parentId'
) {
  const res: any[] = []
  const item = data.find((i: any) => i[valueName] === value) ?? {}
  const fun = (data: any[], item: any) => {
    const parentId = item[pidName]
    const val = data.find((i: any) => i[idName] === parentId)
    if (val) {
      res.push(val[valueName])
      fun(data, val)
    }
  }
  fun(data, item)
  res.reverse()
  return res
}

//树结构中禁用某个节点的自身和其所有的子节点
export function treeDisabledValue(
  tree: any[],
  value: string,
  valueKey: string
) {
  const fun = (tree: any[], disabled = false) => {
    for (const item of tree) {
      if (disabled || item[valueKey] === value) {
        item.disabled = true
      }
      if (item.children && item.children.length !== 0) {
        fun(item.children, item.disabled)
      }
    }
  }
  fun(tree)
  return tree
}

//树结构获取所有的叶子节点
export function treeToLeafKeys(tree: any, keyName?: string) {
  const leafKeys: any[] = []
  const _recurseGetLeaf = (list: any[]) => {
    for (const item of list) {
      if (item.children && item.children.length !== 0) {
        _recurseGetLeaf(item.children)
      } else {
        leafKeys.push(keyName ? item[keyName] : item)
      }
    }
  }
  _recurseGetLeaf(tree)
  return leafKeys
}

export function twoListToTreeSelect(
  list1: any,
  list2: any,
  list1PidKey: string,
  list1LabelKey: string,
  list1ValueKey: string,
  list2LabelKey: string,
  list2ValueKey: string,
  list2list1ValueKey = list1ValueKey
) {
  const newList1 = list1.map((item1: any) => {
    const children: any = []
    list2.forEach((item2: any) => {
      if (item2[list2list1ValueKey] === item1[list1ValueKey]) {
        children.push({
          ...item2,
          label: item2[list2LabelKey],
          value: item2[list2ValueKey]
        })
      }
    })
    if (children.length === 0) {
      //判断是否为叶子节点
      const val = list1.find(
        (i: any) => i[list1PidKey] === item1[list1ValueKey]
      )
      if (!val) {
        return {
          ...item1,
          disabled: true
        }
      } else {
        return {
          ...item1
        }
      }
    } else {
      return {
        ...item1,
        children
      }
    }
  })
  return listToTreeSelect(newList1, list1ValueKey, list1LabelKey, list1PidKey)
}
