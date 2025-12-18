<template>
  <div>
    <h2>Default styles</h2>
    <div class="inline-block mr-2 w-52" v-for="(item, index) in systemdList">
      <el-image style="width: 180px; height: 180px" :src="item.cover" fit="cover" />
      <div>
        <div class="mt-4 mb-4 text-xl font-bold">{{ item.title }}</div>
        <div class="text-[#2A3032]">{{ item.desc }}</div>
      </div>
    </div>
    <div class="flex items-center mt-2">
      <h2 class="inline-block mr-8">User styles</h2>
      <el-icon class="text-[#AFAFAF] text-xl" @click="openDialog">
        <CirclePlus />
      </el-icon>
    </div>

    <div class="inline-block mb-2 mr-2 w-52 h-[310px]" v-for="(item, index) in userList">
      <div class="relative group">
        <div>
          <el-image style="width: 180px; height: 180px" :src="item.cover" fit="cover" />
          <div class="mt-4 mb-4 text-xl font-bold">{{ item.title }}</div>
          <div class="text-[#2A3032]">{{ item.desc }}</div>
        </div>
        <div
          class="absolute inset-0 flex justify-end mt-3 mr-4 transition-opacity duration-300 opacity-0 group-hover:opacity-100">
          <Edit class="w-6 h-6 ml-2 text-white" @click="updateStyleLibraryFunc(item)" />
          <Delete class="w-6 h-6 ml-2 text-white" @click="deleteRow(item)" />
        </div>
      </div>
    </div>

    <el-dialog v-model="dialogFormVisible" :before-close="closeDialog" :title="type === 'create' ? 'Create' : 'Update'"
      destroy-on-close>
      <el-scrollbar height="500px">
        <el-form :model="formData" label-position="right" ref="elFormRef" :rules="rule" label-width="80px">
          <el-form-item label="Title:" prop="title">
            <el-input v-model="formData.title" :clearable="true" placeholder="" />
          </el-form-item>
          <el-form-item label="Desc:" prop="desc">
            <el-input v-model="formData.desc" :clearable="true" placeholder="" />
          </el-form-item>
          <el-form-item label="Prompts:" prop="prompts">
            <el-input type="textarea" v-model="formData.prompts" :clearable="true" placeholder="" />
          </el-form-item>
        </el-form>
      </el-scrollbar>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="closeDialog">Cancel</el-button>
          <el-button type="primary" @click="enterDialog">Submit</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import {
  createStyleLibrary,
  deleteStyleLibrary,
  updateStyleLibrary,
  getStyleLibraryListForUser
} from '@/api/adminStyleLibrary'

import { getDictFunc, formatDate, formatBoolean, filterDict, ReturnArrImg, onDownloadFile } from '@/utils/format'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ref, reactive } from 'vue'
import { useUserStore } from '@/pinia/modules/user'
const userStore = useUserStore()

defineOptions({
  name: 'CszgProject'
})

const systemdList = ref([])
const userList = ref([])

const getStyleData = async () => {
  const table = await getStyleLibraryListForUser({ page: 1, pageSize: 999 })
  if (table.code === 0) {
    systemdList.value = table.data.list.filter(res => res.uid === 0)
    userList.value = table.data.list.filter(res => res.uid !== 0)
  }
}
getStyleData()

const dialogFormVisible = ref(false)
const type = ref('')
const elFormRef = ref()

const formData = ref({
  uid: userStore.userInfo.ID,
  title: '',
  desc: '',
  cover: '',
  prompts: '',
})

// Update Row
const updateStyleLibraryFunc = async (row) => {
  type.value = 'update'
  formData.value = row
  dialogFormVisible.value = true
}

// Deleting a row
const deleteRow = (row) => {
  ElMessageBox.confirm('Are you sure you want to delete it?', 'prompt', {
    confirmButtonText: 'Sure',
    cancelButtonText: 'Cancel',
    type: 'warning'
  }).then(() => {
    deleteStyleLibraryFunc(row)
  })
}

// Open the pop-up window
const openDialog = () => {
  type.value = 'create'
  dialogFormVisible.value = true
}

// Close pop-up
const closeDialog = () => {
  dialogFormVisible.value = false
  formData.value = {
    uid: userStore.userInfo.ID,
    title: '',
    desc: '',
    cover: '',
    prompts: '',
  }
}

// Pop-up confirmation
const enterDialog = async () => {
  let tmp = formData.value
  tmp.cover = 'https://fakeimg.pl/400x400/282828/eae0d0/?retina=1&text=' + encodeURI(tmp.title)
  elFormRef.value?.validate(async (valid) => {
    if (!valid) return
    let res
    switch (type.value) {
      case 'create':
        res = await createStyleLibrary(formData.value)
        break
      case 'update':
        res = await updateStyleLibrary(formData.value)
        break
      default:
        res = await createStyleLibrary(formData.value)
        break
    }
    if (res.code === 0) {
      ElMessage({
        type: 'success',
        message: 'Success'
      })
      closeDialog()
      getStyleData()
    }
  })
}

// Deleting a row
const deleteStyleLibraryFunc = async (row) => {
  const res = await deleteStyleLibrary({ ID: row.ID })
  if (res.code === 0) {
    ElMessage({
      type: 'success',
      message: 'successfully deleted'
    })
    getStyleData()
  }
}
</script>

<style>
.admin-box .el-table td .cell {
  line-height: 20px;
}

.el-descriptions__body .el-descriptions__table.is-bordered .el-descriptions__cell {
  min-width: 90px;
}
</style>
