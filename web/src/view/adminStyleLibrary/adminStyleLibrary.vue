<template>
  <div>
    <div class="gva-table-box">
        <div class="gva-btn-list">
            <el-button type="primary" icon="plus" @click="openDialog">Create</el-button>
        </div>
        <el-table
        ref="multipleTable"
        style="width: 100%"
        tooltip-effect="dark"
        :data="tableData"
        row-key="ID"
        @selection-change="handleSelectionChange"
        >
        <el-table-column align="left" label="Title" prop="title" width="180" />
        <el-table-column align="left" label="Desc" prop="desc" width="240" />
        <el-table-column align="left" label="Cover" prop="cover" width="120">
          <template #default="scope">
            <div style="display: flex; align-items: center">
              <el-image
                style="width: 120px; height:100%;"
                :src="getUrl(scope.row.cover)"
                :preview-src-list="[getUrl(scope.row.cover)]"
                fit="cover"
                preview-teleported
                hide-on-click-modal
              >
                <template #error>
                  <div class="image-slot">
                    <el-icon><icon-picture /></el-icon>
                  </div>
                </template>
              </el-image>
            </div>
          </template>
        </el-table-column>
        <el-table-column align="left" label="Prompts" prop="prompts">
          <template #default="scope">
          <el-tooltip class="box-item" effect="dark">
            <template #content>
              <div class="pb-2 text-xl w-96" v-if="scope.row.prompts">
                <pre style="white-space: pre-wrap; overflow-wrap: break-word;">{{ scope.row.prompts }}</pre>
              </div>
            </template>
            <p class="line-clamp-2">{{ scope.row.prompts }}</p>
          </el-tooltip>
        </template>
      </el-table-column>
        <el-table-column align="left" label="Actions" min-width="120">
            <template #default="scope">
            <el-button type="primary" link icon="edit" class="table-button" @click="updateStyleLibraryFunc(scope.row)">Edit</el-button>
            <el-button type="primary" link icon="delete" @click="deleteRow(scope.row)">Delete</el-button>
            </template>
        </el-table-column>
        </el-table>
        <div class="gva-pagination">
            <el-pagination
            layout="total, sizes, prev, pager, next, jumper"
            :current-page="page"
            :page-size="pageSize"
            :page-sizes="[10, 30, 50, 100]"
            :total="total"
            @current-change="handleCurrentChange"
            @size-change="handleSizeChange"
            />
        </div>
    </div>
    <el-dialog v-model="dialogFormVisible" :before-close="closeDialog" :title="type==='create'?'Create':'Update'" destroy-on-close>
      <el-scrollbar height="500px">
          <el-form :model="formData" label-position="right" ref="elFormRef" :rules="rule" label-width="80px">
            <el-form-item label="Title:"  prop="title" >
              <el-input v-model="formData.title" :clearable="true"  placeholder="" />
            </el-form-item>
            <el-form-item label="Desc:"  prop="desc" >
              <el-input v-model="formData.desc" :clearable="true"  placeholder="" />
            </el-form-item>
            <el-form-item label="Cover:"  prop="cover" >
              <img v-if="formData.cover" :src="formData.cover" fit="cover" style="width: 120px; height:120px;" />
              <upload-image
                v-model:imageUrl="formData.cover"
                :file-size="512"
                :max-w-h="1080"
                class="ml-4 upload-btn-media-library"
                @on-success="coverUpload"
              />
            </el-form-item>
            <el-form-item label="Prompts:"  prop="prompts" >
              <el-input type="textarea" v-model="formData.prompts" :clearable="true"  placeholder="" />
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
  deleteStyleLibraryByIds,
  updateStyleLibrary,
  findStyleLibrary,
  getStyleLibraryList
} from '@/api/adminStyleLibrary'

// Import all the formatting tools. Please keep them as needed.
import { getDictFunc, formatDate, formatBoolean, filterDict, ReturnArrImg, onDownloadFile } from '@/utils/format'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ref, reactive } from 'vue'

import UploadImage from '@/components/upload/image.vue'

import { getUrl } from '@/utils/image'

defineOptions({
    name: 'StyleLibrary'
})

// Automatically generated dictionary (possibly empty) and fields
const formData = ref({
        uid: 0,
        title: '',
        desc: '',
        cover: '',
        prompts: '',
        })


// Validation Rules
const rule = reactive({
})

const coverUpload = (res) =>{
  console.log('coverUpload',res)
  let tmp = formData.value
  tmp.cover = res
  formData.value = tmp
}

const searchRule = reactive({
  createdAt: [
    { validator: (rule, value, callback) => {
      if (searchInfo.value.startCreatedAt && !searchInfo.value.endCreatedAt) {
        callback(new Error('Please enter the end date'))
      } else if (!searchInfo.value.startCreatedAt && searchInfo.value.endCreatedAt) {
        callback(new Error('Please fill in the start date'))
      } else if (searchInfo.value.startCreatedAt && searchInfo.value.endCreatedAt && (searchInfo.value.startCreatedAt.getTime() === searchInfo.value.endCreatedAt.getTime() || searchInfo.value.startCreatedAt.getTime() > searchInfo.value.endCreatedAt.getTime())) {
        callback(new Error('Start date should be before end date'))
      } else {
        callback()
      }
    }, trigger: 'change' }
  ],
})

const elFormRef = ref()
const elSearchFormRef = ref()

// =========== Table Control ===========
const page = ref(1)
const total = ref(0)
const pageSize = ref(10)
const tableData = ref([])
const searchInfo = ref({})

// Reset
const onReset = () => {
  searchInfo.value = {}
  getTableData()
}

// Search
const onSubmit = () => {
  elSearchFormRef.value?.validate(async(valid) => {
    if (!valid) return
    page.value = 1
    pageSize.value = 10
    getTableData()
  })
}

const handleSizeChange = (val) => {
  pageSize.value = val
  getTableData()
}

// Modify page capacity
const handleCurrentChange = (val) => {
  page.value = val
  getTableData()
}

const getTableData = async() => {
  const table = await getStyleLibraryList({ page: page.value, pageSize: pageSize.value, ...searchInfo.value })
  if (table.code === 0) {
    tableData.value = table.data.list
    total.value = table.data.total
    page.value = table.data.page
    pageSize.value = table.data.pageSize
  }
}

getTableData()

// ============== End of table control section ===============

// Get the required dictionary. May be empty. Keep it as needed.
const setOptions = async () =>{
}

// Get the required dictionary. May be empty. Keep it as needed.
setOptions()


// Multiple selection data
const multipleSelection = ref([])
const handleSelectionChange = (val) => {
    multipleSelection.value = val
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


// Batch delete control mark
const deleteVisible = ref(false)

// Multiple selection deletion
const onDelete = async() => {
      const ids = []
      if (multipleSelection.value.length === 0) {
        ElMessage({
          type: 'warning',
          message: 'Please select the data to delete'
        })
        return
      }
      multipleSelection.value &&
        multipleSelection.value.map(item => {
          ids.push(item.ID)
        })
      const res = await deleteStyleLibraryByIds({ ids })
      if (res.code === 0) {
        ElMessage({
          type: 'success',
          message: 'successfully deleted'
        })
        if (tableData.value.length === ids.length && page.value > 1) {
          page.value--
        }
        deleteVisible.value = false
        getTableData()
      }
    }

// Behavior control mark (whether the pop-up window needs to be added or modified)
const type = ref('')

// Update Row
const updateStyleLibraryFunc = async(row) => {
    const res = await findStyleLibrary({ ID: row.ID })
    type.value = 'update'
    if (res.code === 0) {
        formData.value = res.data.restyleLibrary
        dialogFormVisible.value = true
    }
}

// Deleting a row
const deleteStyleLibraryFunc = async (row) => {
    const res = await deleteStyleLibrary({ ID: row.ID })
    if (res.code === 0) {
        ElMessage({
                type: 'success',
                message: 'successfully deleted'
            })
            if (tableData.value.length === 1 && page.value > 1) {
            page.value--
        }
        getTableData()
    }
}

// The pop-up window controls the marker
const dialogFormVisible = ref(false)


// View the details control tags
const detailShow = ref(false)


// Open the Details pop-up window
const openDetailShow = () => {
  detailShow.value = true
}

const getDetails = async (row) => {
  // Open the pop-up window
  const res = await findStyleLibrary({ ID: row.ID })
  if (res.code === 0) {
    formData.value = res.data.restyleLibrary
    openDetailShow()
  }
}

// Close the details pop-up window
const closeDetailShow = () => {
  detailShow.value = false
  formData.value = {
          uid: 0,
          title: '',
          desc: '',
          cover: '',
          prompts: '',
          }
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
        uid: 0,
        title: '',
        desc: '',
        cover: '',
        prompts: '',
        }
}
// Pop-up confirmation
const enterDialog = async () => {
     elFormRef.value?.validate( async (valid) => {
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
                  message: 'Creation/Modification successful'
                })
                closeDialog()
                getTableData()
              }
      })
}

</script>

<style>

</style>
