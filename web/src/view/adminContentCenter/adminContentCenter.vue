<template>
  <div>
    <div class="gva-search-box">
      <el-form ref="elSearchFormRef" :inline="true" :model="searchInfo" class="demo-form-inline" :rules="searchRule" @keyup.enter="onSubmit">
        <el-form-item label="Creation Date" prop="createdAt">
          <template #label>
            <span>
              Creation Date
              <el-tooltip content="The search range includes the start date (inclusive) to the end date (exclusive)">
                <el-icon><QuestionFilled /></el-icon>
              </el-tooltip>
            </span>
          </template>
          <el-date-picker v-model="searchInfo.startCreatedAt" type="datetime" placeholder="Start Date" :disabled-date="time => searchInfo.endCreatedAt ? time.getTime() > searchInfo.endCreatedAt.getTime() : false"></el-date-picker>
          —
          <el-date-picker v-model="searchInfo.endCreatedAt" type="datetime" placeholder="End Date" :disabled-date="time => searchInfo.startCreatedAt ? time.getTime() < searchInfo.startCreatedAt.getTime() : false"></el-date-picker>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="search" @click="onSubmit">Search</el-button>
          <el-button icon="refresh" @click="onReset">Reset</el-button>
        </el-form-item>
      </el-form>
    </div>
    <div class="gva-table-box">
      <div class="gva-btn-list">
        <el-button type="primary" icon="plus" @click="openDialog">Add New</el-button>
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
        <el-table-column align="left" label="Date" width="180">
          <template #default="scope">{{ formatDate(scope.row.CreatedAt) }}</template>
        </el-table-column>
        <el-table-column align="left" label="User ID" prop="uid" width="120" />
        <el-table-column align="left" label="Material" prop="material" width="120" />
        <el-table-column align="left" label="Company Name" prop="companyName" width="120" />
        <el-table-column align="left" label="Industry" prop="industry" width="120" />
        <el-table-column align="left" label="Location" prop="location" width="120" />
        <el-table-column align="left" label="Owner Information" prop="ownerInfo" width="120" />
        <el-table-column align="left" label="Highlights" prop="highlights" width="120" />
        <el-table-column align="left" label="Generated Content" prop="generatedContent" width="120" />
        <el-table-column align="left" label="Actions" min-width="120">
          <template #default="scope">
            <el-button type="primary" link class="table-button" @click="getDetails(scope.row)">
              <el-icon style="margin-right: 5px"><InfoFilled /></el-icon>
              View Details
            </el-button>
            <el-button type="primary" link icon="edit" class="table-button" @click="updateContentCenterFunc(scope.row)">Modify</el-button>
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
    <el-dialog v-model="dialogFormVisible" :before-close="closeDialog" :title="type==='create'?'Add':'Modify'" destroy-on-close>
      <el-scrollbar height="500px">
        <el-form :model="formData" label-position="right" ref="elFormRef" :rules="rule" label-width="80px">
          <el-form-item label="User ID:"  prop="uid" >
            <el-input v-model.number="formData.uid" :clearable="true" placeholder="Please enter User ID" />
          </el-form-item>
          <el-form-item label="Material:"  prop="material" >
          </el-form-item>
          <el-form-item label="Company Name:"  prop="companyName" >
            <el-input v-model="formData.companyName" :clearable="true"  placeholder="Please enter Company Name" />
          </el-form-item>
          <el-form-item label="Industry:"  prop="industry" >
            <el-input v-model="formData.industry" :clearable="true"  placeholder="Please enter Industry" />
          </el-form-item>
          <el-form-item label="Location:"  prop="location" >
            <el-input v-model="formData.location" :clearable="true"  placeholder="Please enter Location" />
          </el-form-item>
          <el-form-item label="Owner Information:"  prop="ownerInfo" >
            <el-input v-model="formData.ownerInfo" :clearable="true"  placeholder="Please enter Owner Information" />
          </el-form-item>
          <el-form-item label="Highlights:"  prop="highlights" >
          </el-form-item>
          <el-form-item label="Generated Content:"  prop="generatedContent" >
            <el-input v-model="formData.generatedContent" :clearable="true"  placeholder="Please enter Generated Content" />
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
          <el-descriptions-item label="User ID">
              {{ formData.uid }}
          </el-descriptions-item>
          <el-descriptions-item label="Material">
              {{ formData.material }}
          </el-descriptions-item>
          <el-descriptions-item label="Company Name">
              {{ formData.companyName }}
          </el-descriptions-item>
          <el-descriptions-item label="Industry">
              {{ formData.industry }}
          </el-descriptions-item>
          <el-descriptions-item label="Location">
              {{ formData.location }}
          </el-descriptions-item>
          <el-descriptions-item label="Owner Information">
              {{ formData.ownerInfo }}
          </el-descriptions-item>
          <el-descriptions-item label="Highlights">
              {{ formData.highlights }}
          </el-descriptions-item>
          <el-descriptions-item label="Generated Content">
              {{ formData.generatedContent }}
          </el-descriptions-item>
        </el-descriptions>
      </el-scrollbar>
    </el-dialog>
  </div>
</template>

<script setup>
import {
  createContentCenter,
  deleteContentCenter,
  deleteContentCenterByIds,
  updateContentCenter,
  findContentCenter,
  getContentCenterList
} from '@/api/adminContentCenter'

// Import all the formatting tools. Please keep them as needed.
import { getDictFunc, formatDate, formatBoolean, filterDict, ReturnArrImg, onDownloadFile } from '@/utils/format'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ref, reactive } from 'vue'

defineOptions({
    name: 'ContentCenter'
})

const formData = ref({
        uid: 0,
        companyName: '',
        industry: '',
        location: '',
        ownerInfo: '',
        generatedContent: '',
        })


const rule = reactive({
})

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
  const table = await getContentCenterList({ page: page.value, pageSize: pageSize.value, ...searchInfo.value })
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
            deleteContentCenterFunc(row)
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
      const res = await deleteContentCenterByIds({ ids })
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
const updateContentCenterFunc = async(row) => {
    const res = await findContentCenter({ ID: row.ID })
    type.value = 'update'
    if (res.code === 0) {
        formData.value = res.data.recontentCenter
        dialogFormVisible.value = true
    }
}


// Deleting a row
const deleteContentCenterFunc = async (row) => {
    const res = await deleteContentCenter({ ID: row.ID })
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


// Open Details
const getDetails = async (row) => {
  // Open the pop-up window
  const res = await findContentCenter({ ID: row.ID })
  if (res.code === 0) {
    formData.value = res.data.recontentCenter
    openDetailShow()
  }
}


// Close the details pop-up window
const closeDetailShow = () => {
  detailShow.value = false
  formData.value = {
          uid: 0,
          companyName: '',
          industry: '',
          location: '',
          ownerInfo: '',
          generatedContent: '',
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
        companyName: '',
        industry: '',
        location: '',
        ownerInfo: '',
        generatedContent: '',
        }
}
// Pop-up confirmation
const enterDialog = async () => {
     elFormRef.value?.validate( async (valid) => {
             if (!valid) return
              let res
              switch (type.value) {
                case 'create':
                  res = await createContentCenter(formData.value)
                  break
                case 'update':
                  res = await updateContentCenter(formData.value)
                  break
                default:
                  res = await createContentCenter(formData.value)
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
