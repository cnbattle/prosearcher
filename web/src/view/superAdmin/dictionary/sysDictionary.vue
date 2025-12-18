<template>
  <div>
    <div class="flex gap-4 dict-box">
      <div class="w-64 p-4 bg-white">
        <div class="flex items-center justify-between">
          <span class="font-bold text">Dictionary list</span>
          <el-button type="primary" @click="openDialog">
            Create
          </el-button>
        </div>
        <el-scrollbar class="mt-4" style="height: calc(100vh - 300px)">
          <div v-for="dictionary in dictionaryData" :key="dictionary.ID"
            class="flex items-center justify-between px-2 py-4 mt-2 rounded cursor-pointer hover:bg-blue-50 hover:text-gray-800 group bg-gray-50"
            :class="selectID === dictionary.ID && 'active'" @click="toDetail(dictionary)">
            <span class="max-w-[160px] truncate">{{ dictionary.name }}</span>
            <div>
              <el-icon class="group-hover:text-blue-500"
                :class="selectID === dictionary.ID ? 'text-white-800' : 'text-blue-500'"
                @click.stop="updateSysDictionaryFunc(dictionary)">
                <Edit />
              </el-icon>
              <el-popover v-model:visible="dictionary.visible" placement="top" width="160">
                <p>Are you sure you want to delete it？</p>
                <div style="text-align: right; margin-top: 8px;">
                  <el-button type="primary" link @click="dictionary.visible = false">Cancel</el-button>
                  <el-button type="primary" @click="deleteSysDictionaryFunc(dictionary)">Confirm</el-button>
                </div>
                <template #reference>
                  <el-icon class="ml-2 group-hover:text-red-500"
                    :class="selectID === dictionary.ID ? 'text-white-800' : 'text-red-500'">
                    <Delete />
                  </el-icon>
                </template>
              </el-popover>
            </div>
          </div>
        </el-scrollbar>
      </div>
      <div class="flex-1 bg-white">
        <sysDictionaryDetail :sys-dictionary-i-d="selectID" />
      </div>
    </div>
    <el-dialog v-model="dialogFormVisible" :before-close="closeDialog"
      :title="type === 'create' ? 'Add Dictionary' : 'Edit Dictionary'">
      <el-form ref="dialogForm" :model="formData" :rules="rules" label-width="130px">
        <el-form-item label="Dictionary Name" prop="name">
          <el-input v-model="formData.name" placeholder="Please enter the dictionary name" clearable
            :style="{ width: '100%' }" />
        </el-form-item>
        <el-form-item label="Dictionary Type" prop="type">
          <el-input v-model="formData.type" placeholder="Please enter the dictionary type" clearable
            :style="{ width: '100%' }" />
        </el-form-item>
        <el-form-item label="Status" prop="status" required>
          <el-switch v-model="formData.status" active-text="Active" inactive-text="Inactive" />
        </el-form-item>
        <el-form-item label="Description" prop="desc">
          <el-input v-model="formData.desc" placeholder="Please enter the description" clearable
            :style="{ width: '100%' }" />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="closeDialog">Cancel</el-button>
          <el-button type="primary" @click="enterDialog">Confirm</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import {
  createSysDictionary,
  deleteSysDictionary,
  updateSysDictionary,
  findSysDictionary,
  getSysDictionaryList,
} from '@/api/sysDictionary' 
import { ref } from 'vue'
import { ElMessage } from 'element-plus'

import sysDictionaryDetail from './sysDictionaryDetail.vue'
import { Edit } from '@element-plus/icons-vue'

// Define the component's name
defineOptions({
  name: 'SysDictionary',
})

// Reference to hold the selected dictionary ID
const selectID = ref(1)

// Reactive form data object
const formData = ref({
  name: null,
  type: null,
  status: true,
  desc: null,
})
// Validation rules for the form
const rules = ref({
  name: [
    {
      required: true,
      message: 'Please enter the dictionary name',
      trigger: 'blur',
    },
  ],
  type: [
    {
      required: true,
      message: 'Please enter the English dictionary type',
      trigger: 'blur',
    },
  ],
  desc: [
    {
      required: true,
      message: 'Please enter the description',
      trigger: 'blur',
    },
  ],
})

// Reactive data for the dictionary table
const dictionaryData = ref([])

// Function to fetch and set the dictionary table data
const getTableData = async () => {
  const res = await getSysDictionaryList()
  if (res.code === 0) {
    dictionaryData.value = res.data
  }
}

getTableData()

// Function to handle row selection and set the detail view
const toDetail = (row) => {
  selectID.value = row.ID
}

// Reactive reference to control the dialog visibility
const dialogFormVisible = ref(false)
// Reference to hold the operation type (create or update)
const type = ref('')

// Function to fetch and display an existing dictionary for update
const updateSysDictionaryFunc = async (row) => {
  const res = await findSysDictionary({ ID: row.ID, status: row.status })
  type.value = 'update'
  if (res.code === 0) {
    formData.value = res.data.resysDictionary
    dialogFormVisible.value = true
  }
}

// Function to close the dialog and reset the form
const closeDialog = () => {
  dialogFormVisible.value = false
  formData.value = {
    name: null,
    type: null,
    status: true,
    desc: null,
  }
}

// Function to delete a dictionary entry
const deleteSysDictionaryFunc = async (row) => {
  row.visible = false
  const res = await deleteSysDictionary({ ID: row.ID })
  if (res.code === 0) {
    ElMessage({
      type: 'success',
      message: 'Deleted successfully',
    })
    getTableData()
  }
}

// Reference to the form for validation purposes
const dialogForm = ref(null)

// Function to handle form submission for create or update operations
const enterDialog = async () => {
  dialogForm.value.validate(async (valid) => {
    if (!valid) return
    let res
    switch (type.value) {
      case 'create':
        res = await createSysDictionary(formData.value)
        break
      case 'update':
        res = await updateSysDictionary(formData.value)
        break
      default:
        res = await createSysDictionary(formData.value)
        break
    }
    if (res.code === 0) {
      ElMessage.success('Operation successful')
      closeDialog()
      getTableData()
    }
  })
}

// Function to open the create dictionary dialog
const openDialog = () => {
  type.value = 'create'
  dialogFormVisible.value = true
}
</script>

<style>
.dict-box {
  height: calc(100vh - 240px);
}

.active {
  background-color: var(--el-color-primary) !important;
  color: #fff;
}
</style>
