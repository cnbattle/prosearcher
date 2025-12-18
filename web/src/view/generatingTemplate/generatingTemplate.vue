<template>
  <div>
    <div class="gva-search-box">
      <el-form ref="elSearchFormRef" :inline="true" :model="searchInfo" class="demo-form-inline" :rules="searchRule" @keyup.enter="onSubmit">
 
        <el-form-item label="Title" prop="title">
         <el-input v-model="searchInfo.title" placeholder="title" />

        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="search" @click="onSubmit">Search</el-button>
          <el-button icon="refresh" @click="onReset">Reset</el-button>
        </el-form-item>
      </el-form>
    </div>
    <div class="gva-table-box">
        <div class="gva-btn-list">
            <el-button type="primary" icon="plus" @click="openDialog">Create</el-button>
            <el-popover v-model:visible="deleteVisible" :disabled="!multipleSelection.length" placement="top" width="160">
            <p>Are you sure you want to delete it?</p>
            <div style="text-align: right; margin-top: 8px;">
                <el-button type="primary" link @click="deleteVisible = false">Cancel</el-button>
                <el-button type="primary" @click="onDelete">Confirm</el-button>
            </div>
            <template #reference>
                <el-button icon="delete" style="margin-left: 10px;" :disabled="!multipleSelection.length" @click="deleteVisible = true">Delete</el-button>
            </template>
            </el-popover>
        </div>
        <el-table
        ref="multipleTable"
        style="width: 100%"
        tooltip-effect="dark"
        :data="tableData"
        row-key="ID"
        @selection-change="handleSelectionChange"
        >
        <el-table-column type="selection" width="55" />
        <el-table-column align="left" label="Title" prop="title" width="180" />
        <el-table-column align="left" label="Template" prop="template">
          <template #default="scope">
            <p class="line-clamp-2">{{ scope.row.template }}</p>
          </template>
        </el-table-column>
        <el-table-column align="left" label="Status" prop="status" width="120">
            <template #default="scope">
              <span v-if="scope.row.status">Enable</span>
              <span v-else>Disable</span>
            </template>
        </el-table-column>
        <el-table-column align="left" label="Actions" min-width="120">
            <template #default="scope">
            <el-button type="primary" link class="table-button" @click="getDetails(scope.row)">
                View Details
            </el-button>
            <el-button type="primary" link class="table-button" @click="updateGeneratingTemplateFunc(scope.row)">Edit</el-button>
            <el-button type="primary" link @click="deleteRow(scope.row)">Delete</el-button>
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
    <el-dialog v-model="dialogFormVisible" :before-close="closeDialog" :title="type==='create'?'Add':'Modify'" destroy-on-close>
      <el-scrollbar height="500px">
          <el-form :model="formData" label-position="right" ref="elFormRef" :rules="rule" label-width="80px">
            <el-form-item label="Title:"  prop="title" >
              <el-input v-model="formData.title" :clearable="true"  placeholder="Title" />
            </el-form-item>
            <el-form-item label="Template:" prop="template" >
              <el-input type="textarea" 
              :rows="10" v-model="formData.template" :clearable="true"  placeholder="Template" />

              <div class="flex">
                <div class="p-1 pl-3 pr-3 mt-2 font-bold text-white bg-yellow-600 rounded-md">
                  <span v-pre>OwnerName placeholder is <code>{{NAME}}</code>, LLM message placeholder is <code>{{LLM}}</code></span>
                </div>
                <el-tooltip class="box-item" effect="dark">
                    <template #content>
                      <div class="pb-2 text-xl w-[600px]" >
                        <pre v-pre  class="w-[600px]" style="white-space: pre-wrap; overflow-wrap: break-word;">Hi {{NAME}},<br><br>I'm a former Navy F18 pilot turned entrepreneur. After 375 carrier arrested landings, 3 combat deployments, and nearly 12 years in the Navy, I departed the service and joined a software company. I now lead 37th & Moss, a company backed by commitments from institutional investors to acquire a controlling interest in a single company. <br><br>{{LLM}}<br><br>Looking forward to hearing from you.<br><br>All the best,<br>Nick</pre>
                      </div>
                    </template>
                    <span class="p-1 pl-3 pr-3 mt-2 font-bold">Example</span>
                  </el-tooltip>
                      
              </div>
              
              <!-- <el-alert class="mt-2" title="LLM message placeholder is <code>{{LLM}}</code> " type="warning" :closable="false"/> -->
            </el-form-item>
            <el-form-item label="Status:"  prop="status" >
              <el-switch v-model="formData.status" active-color="#13ce66" inactive-color="#ff4949" active-text="Enable" inactive-text="Disable" clearable ></el-switch>
            </el-form-item>
          </el-form>
      </el-scrollbar>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="closeDialog">Cancel</el-button>
          <el-button type="primary" @click="enterDialog">Confirm</el-button>
        </div>
      </template>
    </el-dialog>

    <el-dialog v-model="detailShow" style="width: 800px" lock-scroll :before-close="closeDetailShow" title="View Details" destroy-on-close>
      <el-scrollbar height="550px">
        <el-descriptions column="1" border>
                <el-descriptions-item label="Title">
                        {{ formData.title }}
                </el-descriptions-item>
                <el-descriptions-item label="Template">
                        {{ formData.template }}
                </el-descriptions-item>
                <el-descriptions-item label="Status">
              <span v-if="formData.status">Enable</span>
              <span v-else>Disable</span>
                </el-descriptions-item>
        </el-descriptions>
      </el-scrollbar>
    </el-dialog>
  </div>
</template>

<script setup>
import {
  createGeneratingTemplate,
  deleteGeneratingTemplate,
  deleteGeneratingTemplateByIds,
  updateGeneratingTemplate,
  findGeneratingTemplate,
  getGeneratingTemplateList
} from '@/api/generatingTemplate'

// Import all the formatting tools. Please keep them as needed.
import { getDictFunc, formatDate, formatBoolean, filterDict, ReturnArrImg, onDownloadFile } from '@/utils/format'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ref, reactive } from 'vue'

defineOptions({
    name: 'GeneratingTemplate'
})

const formData = ref({
        title: '',
        template: '',
        status: false,
        })

const rule = reactive({
})

const searchRule = reactive({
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
    if (searchInfo.value.status === ""){
        searchInfo.value.status=null
    }
    getTableData()
  })
}

const handleSizeChange = (val) => {
  pageSize.value = val
  getTableData()
}

const handleCurrentChange = (val) => {
  page.value = val
  getTableData()
}

const getTableData = async() => {
  const table = await getGeneratingTemplateList({ page: page.value, pageSize: pageSize.value, ...searchInfo.value })
  if (table.code === 0) {
    tableData.value = table.data.list
    total.value = table.data.total
    page.value = table.data.page
    pageSize.value = table.data.pageSize
  }
}

getTableData()

const setOptions = async () =>{
}

setOptions()


const multipleSelection = ref([])
const handleSelectionChange = (val) => {
    multipleSelection.value = val
}

const deleteRow = (row) => {
    ElMessageBox.confirm('Are you sure you want to delete it?', 'prompt', {
        confirmButtonText: 'Sure',
        cancelButtonText: 'Cancel',
        type: 'warning'
    }).then(() => {
            deleteGeneratingTemplateFunc(row)
        })
    }


const deleteVisible = ref(false)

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
      const res = await deleteGeneratingTemplateByIds({ ids })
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

const type = ref('')

const updateGeneratingTemplateFunc = async(row) => {
    const res = await findGeneratingTemplate({ ID: row.ID })
    type.value = 'update'
    if (res.code === 0) {
        formData.value = res.data.regeneratingTemplate
        dialogFormVisible.value = true
    }
}

const deleteGeneratingTemplateFunc = async (row) => {
    const res = await deleteGeneratingTemplate({ ID: row.ID })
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

const dialogFormVisible = ref(false)

const detailShow = ref(false)

const openDetailShow = () => {
  detailShow.value = true
}

const getDetails = async (row) => {
  const res = await findGeneratingTemplate({ ID: row.ID })
  if (res.code === 0) {
    formData.value = res.data.regeneratingTemplate
    openDetailShow()
  }
}

const closeDetailShow = () => {
  detailShow.value = false
  formData.value = {
          title: '',
          template: '',
          status: false,
          }
}

const openDialog = () => {
    type.value = 'create'
    dialogFormVisible.value = true
}

const closeDialog = () => {
    dialogFormVisible.value = false
    formData.value = {
        title: '',
        template: '',
        status: false,
        }
}

const enterDialog = async () => {
     elFormRef.value?.validate( async (valid) => {
             if (!valid) return
              let res
              switch (type.value) {
                case 'create':
                  res = await createGeneratingTemplate(formData.value)
                  break
                case 'update':
                  res = await updateGeneratingTemplate(formData.value)
                  break
                default:
                  res = await createGeneratingTemplate(formData.value)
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
