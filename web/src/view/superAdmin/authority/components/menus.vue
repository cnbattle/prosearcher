<template>
  <div>
    <div class="sticky top-0.5 z-10 bg-white">
      <el-input
        v-model="filterText"
        class="w-3/5"
        placeholder="Filter"
      />
      <el-button
        class="float-right"
        type="primary"
        @click="confirmRelation"
      >Confirm</el-button>
    </div>
    <div class="clear-both tree-content">
      <el-scrollbar>
        <el-tree
          ref="menuTree"
          :data="menuTreeData"
          :default-checked-keys="menuTreeIds"
          :props="menuDefaultProps"
          default-expand-all
          highlight-current
          node-key="ID"
          show-checkbox
          :filter-node-method="filterNode"
          @check="nodeChange"
        >
          <template #default="{ node , data }">
            <span class="custom-tree-node">
              <span>{{ node.label }}</span>
              <span>
                <el-button
                  type="primary"
                  link
                  :style="{color:row.defaultRouter === data.name?'#E6A23C':'#85ce61'}"
                  :disabled="!node.checked"
                  @click="setDefault(data)"
                >
                  {{ row.defaultRouter === data.name ? "Home" : "Set as Home" }}
                </el-button>
              </span>
              <span v-if="data.menuBtn.length">
                <el-button
                  type="primary"
                  link
                  @click="() => openBtn(data)"
                >
                  Allocate Buttons
                </el-button>
              </span>
            </span>
          </template>
        </el-tree>
      </el-scrollbar>
    </div>
    <el-dialog
      v-model="btnVisible"
      title="Allocate Buttons"
      destroy-on-close
    >
      <el-table
        ref="btnTableRef"
        :data="btnData"
        row-key="ID"
        @selection-change="handleSelectionChange"
      >
        <el-table-column
          type="selection"
          width="55"
        />
        <el-table-column
          label="Button Name"
          prop="name"
        />
        <el-table-column
          label="Button Description"
          prop="desc"
        />
      </el-table>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="closeDialog">Cancel</el-button>
          <el-button
            type="primary"
            @click="confirmDialog"
          >Confirm</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { getBaseMenuTree, getMenuAuthority, addMenuAuthority } from '@/api/menu'
import { updateAuthority } from '@/api/authority'
import { getAuthorityBtnApi, setAuthorityBtnApi } from '@/api/authorityBtn'
import { nextTick, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'

defineOptions({
  name: 'Menus'
})

const props = defineProps({
  row: {
    default: () => {
      return {}
    },
    type: Object
  }
})

const emit = defineEmits(['changeRow'])
const filterText = ref('')
const menuTreeData = ref([])
const menuTreeIds = ref([])
const needConfirm = ref(false)
const menuDefaultProps = ref({
  children: 'children',
  label: (data) => {
    return data.meta.title
  }
})

const init = async() => {
  // Get all menu trees
  const res = await getBaseMenuTree()
  menuTreeData.value = res.data.menus
  const res1 = await getMenuAuthority({ authorityId: props.row.authorityId })
  const menus = res1.data.menus
  const arr = []
  menus.forEach((item) => {
    // Prevent checking the parent and causing all children to be checked
    if (!menus.some(same => same.parentId === item.menuId)) {
      arr.push(Number(item.menuId))
    }
  })
  menuTreeIds.value = arr
}

init()

const setDefault = async(data) => {
  const res = await updateAuthority({ authorityId: props.row.authorityId, AuthorityName: props.row.authorityName, parentId: props.row.parentId, defaultRouter: data.name })
  if (res.code === 0) {
    ElMessage({ type: 'success', message: 'Set successfully' })
    emit('changeRow', 'defaultRouter', res.data.authority.defaultRouter)
  }
}
const nodeChange = () => {
  needConfirm.value = true
}
// Unified method for intercepting switches exposed to the outside layer
const enterAndNext = () => {
  confirmRelation()
}
// Confirm method for the relation tree
const menuTree = ref(null)
const confirmRelation = async() => {
  const checkArr = menuTree.value.getCheckedNodes(false, true)
  const res = await addMenuAuthority({
    menus: checkArr,
    authorityId: props.row.authorityId
  })
  if (res.code === 0) {
    ElMessage({
      type: 'success',
      message: 'Menu settings successful!'
    })
  }
}

defineExpose({ enterAndNext, needConfirm })

const btnVisible = ref(false)

const btnData = ref([])
const multipleSelection = ref([])
const btnTableRef = ref()
let menuID = ''
const openBtn = async(data) => {
  menuID = data.ID
  const res = await getAuthorityBtnApi({ menuID: menuID, authorityId: props.row.authorityId })
  if (res.code === 0) {
    openDialog(data)
    await nextTick()
    if (res.data.selected) {
      res.data.selected.forEach((id) => {
        btnData.value.some((item) => {
          if (item.ID === id) {
            btnTableRef.value.toggleRowSelection(item, true)
          }
        })
      })
    }
  }
}

const handleSelectionChange = (val) => {
  multipleSelection.value = val
}

const openDialog = (data) => {
  btnVisible.value = true
  btnData.value = data.menuBtn
}

const closeDialog = () => {
  btnVisible.value = false
}

const confirmDialog = async() => {
  const selected = multipleSelection.value.map((item) => item.ID)
  const res = await setAuthorityBtnApi({
    menuID,
    selected,
    authorityId: props.row.authorityId
  })
  if (res.code === 0) {
    ElMessage({ type: 'success', message: 'Settings successful' })
    btnVisible.value = false
  }
}

const filterNode = (value, data) => {
  if (!value) return true
  // console.log(data.meta.title)
  return data.meta.title.toLowerCase().includes(value.toLowerCase())
}

watch(filterText, (val) => {
  menuTree.value.filter(val)
})

</script>

<style lang="scss" scoped>
.custom-tree-node{
  span+span{
    @apply ml-3;
  }
}
</style>
