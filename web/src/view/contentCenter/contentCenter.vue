<template>
  <div>
    <h2>Content center</h2>
    <div class="mt-5 mb-5">
      <div class="w-[350px] inline-block mr-6"><el-input v-model="searchInfo.keyword" :clearable="true"
          @keyup.enter="onSubmit" placeholder="Search by company or owner's name or batch sn" /></div>
      <el-button class="rounded-[45px]" type="primary" plain @click="exprtToCSV">Export to CSV</el-button>
    </div>

    <el-table ref="multipleTable" style="width: 100%" tooltip-effect="dark" :data="tableData" row-key="ID"
      @selection-change="handleSelectionChange">
      
      <el-table-column type="selection" width="55" />
      
      <el-table-column align="left" label="BatchSN" prop="batchSN" width="200" />
      <el-table-column align="left" label="ID" prop="ID" width="60" />
      <el-table-column align="left" label="Company name" prop="companyName" width="150" />
      <el-table-column align="left" label="Industry" prop="industry" width="110" />
      <el-table-column align="left" label="Location" prop="location" width="110" />
      <el-table-column align="left" label="Owner name" prop="ownerName" width="110" />
      <el-table-column align="left" label="Owner info" prop="ownerInfo" width="110" />
      <el-table-column align="left" label="Template Name" prop="templateName" width="130" />
      <el-table-column align="left" label="Status" prop="status" width="210">
        <template #default="scope">
          <el-tag v-if="scope.row.batchSN != '' && scope.row.status === 0" type="info">to be confirmed</el-tag>
          <el-tag v-if="scope.row.batchSN != '' && scope.row.status === 1" type="info">Highlights analyzing</el-tag>
          <el-tag v-if="scope.row.batchSN != '' && scope.row.status === 2" type="warning">in the queue</el-tag>
          <el-tag v-if="scope.row.batchSN != '' && scope.row.status === 9" type="success">finish</el-tag>
          <el-tag v-if="scope.row.batchSN == ''" type="success">finish</el-tag>
        </template>
      </el-table-column>
      <el-table-column align="left" label="Information Source" prop="informationSource" width="180">
        <template #default="scope">
          <p class="line-clamp-2">{{ scope.row.informationSource }}</p>
        </template>
      </el-table-column>
      <el-table-column align="left" label="Analyze Text" prop="analyzeText" width="180">
        <template #default="scope">
          <p class="line-clamp-2">{{ scope.row.analyzeText }}</p>
        </template>
      </el-table-column>
      <el-table-column align="left" label="Generated content" prop="generatedContent" width="180">
        <template #default="scope">
          <p class="line-clamp-2">{{ scope.row.generatedContent }}</p>
        </template>
      </el-table-column>
      <el-table-column fixed="right" label="Actions" min-width="180">
          <template #default="scope">
            <el-button type="primary" link class="table-button" @click="getDetails(scope.row)">View Details</el-button>
            <!-- <el-button type="primary" link icon="edit" class="table-button" @click="updateContentCenterFunc(scope.row)">Modify</el-button>-->
            <el-button type="primary" link @click="deleteRow(scope.row)">Delete</el-button> 
          </template>
        </el-table-column>
    </el-table>
    <div class="gva-pagination">
      <el-pagination layout="total, prev, pager, next, jumper" :current-page="page" :page-size="pageSize"
        :page-sizes="[10, 30, 50, 100]" :total="total" @current-change="handleCurrentChange"
        @size-change="handleSizeChange" />
    </div>

    <el-dialog v-model="dialogFormVisible" :before-close="closeDialog" :title="type === 'create' ? 'Add' : 'Modify'"
      destroy-on-close>
      <el-scrollbar height="500px">
        <el-form ref="elFormRef" :model="formData" label-position="right" :rules="rule" label-width="80px">
          <el-form-item label="User ID:" prop="uid">
            <el-input v-model.number="formData.uid" :clearable="true" placeholder="Please enter user ID" />
          </el-form-item>
          <el-form-item label="Basic Material:" prop="material" />
          <el-form-item label="Company Name:" prop="companyName">
            <el-input v-model="formData.companyName" :clearable="true" placeholder="Please enter company name" />
          </el-form-item>
          <el-form-item label="Industry:" prop="industry">
            <el-input v-model="formData.industry" :clearable="true" placeholder="Please enter industry" />
          </el-form-item>
          <el-form-item label="Location:" prop="location">
            <el-input v-model="formData.location" :clearable="true" placeholder="Please enter location" />
          </el-form-item>
          <el-form-item label="Owner Information:" prop="ownerInfo">
            <el-input v-model="formData.ownerInfo" :clearable="true" placeholder="Please enter owner information" />
          </el-form-item>
          <el-form-item label="Template Name:" prop="templateName">
            <el-input v-model="formData.templateName" :clearable="true" placeholder="Please enter owner information" />
          </el-form-item>
          <el-form-item label="Highlights:" prop="highlights" />
          <el-form-item label="Generated Content:" prop="generatedContent">
            <el-input v-model="formData.generatedContent" :clearable="true"
              placeholder="Please enter generated content" />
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
          <el-descriptions-item label="Company Name">
              {{ formData.companyName }}
          </el-descriptions-item>
          <el-descriptions-item label="Industry">
              {{ formData.industry }}
          </el-descriptions-item>
          <el-descriptions-item label="Location">
              {{ formData.location }}
          </el-descriptions-item>
          <el-descriptions-item label="Owner Name">
              {{ formData.ownerName }}
          </el-descriptions-item>
          <el-descriptions-item label="Owner Info">
              {{ formData.ownerInfo }}
          </el-descriptions-item>
          <el-descriptions-item label="Template Name">
              {{ formData.templateName }}
          </el-descriptions-item>
          <el-descriptions-item label="Information Source">
            <VueMarkdown :source="formData.informationSource" />
          </el-descriptions-item>
          <el-descriptions-item label="Analyze Text">
            <VueMarkdown :source="formData.analyzeText" />
          </el-descriptions-item>
          <el-descriptions-item label="Generated Content">
            <VueMarkdown :source="formData.generatedContent" />
          </el-descriptions-item>
        </el-descriptions>
      </el-scrollbar>
    </el-dialog>
  </div>
</template>

<script setup>
import {
  exportCSV,
  createContentCenter,
  deleteContentCenter,
  deleteContentCenterByIds,
  updateContentCenter,
  findContentCenter,
  getContentCenterListUser
} from '@/api/adminContentCenter'

import { getDictFunc, formatDate, formatBoolean, filterDict, ReturnArrImg, onDownloadFile } from '@/utils/format'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ref, reactive } from 'vue'

import VueMarkdown from 'vue-markdown-render'
import { useBtnAuth } from '@/utils/btnAuth'
import { useRouter } from 'vue-router'

const searchInfo = ref({
  keyword: '',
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


const elFormRef = ref()
const page = ref(1)
const total = ref(0)
const pageSize = ref(10)
const tableData = ref([])

const handleSizeChange = (val) => {
  pageSize.value = val
  getTableData()
}

const handleCurrentChange = (val) => {
  page.value = val
  getTableData()
}

setInterval(function () {
    let count = tableData.value.filter(item => item.status === 9).length; 
    if(count != tableData.value.length){
      getTableData()
    }
  }, 2000);

const getTableData = async () => {
  const table = await getContentCenterListUser(
    { page: page.value, pageSize: pageSize.value, ...searchInfo.value },
    true // donNotShowLoading
  )
  if (table.code === 0 && JSON.stringify(table.data.list) !== JSON.stringify(tableData.value)) {
    tableData.value = table.data.list
    total.value = table.data.total
    page.value = table.data.page
    pageSize.value = table.data.pageSize
  }
}

getTableData()

const setOptions = async () => {
}

setOptions()

const onSubmit = () => {
  page.value = 1
  pageSize.value = 10
  getTableData()
}

const exprtToCSV = async () => {
  const ids = []
  multipleSelection.value &&
    multipleSelection.value.map(item => {
      ids.push(item.ID)
    })
    
  const response = await exportCSV({ ids: ids,  ...searchInfo.value })
  const blob = new Blob([response.data], { type: response.headers['content-type'] });
  const link = document.createElement('a');
  const url = URL.createObjectURL(blob);
  link.href = url;
  link.setAttribute('download', `export-`+new Date().getTime()+`.csv`);
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(url);
}

const multipleSelection = ref([])
const handleSelectionChange = (val) => {
  multipleSelection.value = val
}

const deleteRow = (row) => {
  ElMessageBox.confirm('Are you sure you want to delete it?', 'Prompt', {
    confirmButtonText: 'Confirm',
    cancelButtonText: 'Cancel',
    type: 'warning'
  }).then(() => {
    deleteContentCenterFunc(row)
  })
}

const deleteVisible = ref(false)

const onDelete = async () => {
  const ids = []
  if (multipleSelection.value.length === 0) {
    ElMessage({
      type: 'warning',
      message: 'Please select the data to be deleted'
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
      message: 'Delete successful'
    })
    if (tableData.value.length === ids.length && page.value > 1) {
      page.value--
    }
    deleteVisible.value = false
    getTableData()
  }
}

const type = ref('')

const deleteContentCenterFunc = async (row) => {
  const res = await deleteContentCenter({ ID: row.ID })
  if (res.code === 0) {
    ElMessage({
      type: 'success',
      message: 'Delete successful'
    })
    if (tableData.value.length === 1 && page.value > 1) {
      page.value--
    }
    getTableData()
  }
}

const dialogFormVisible = ref(false)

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

// View the details control tags
const detailShow = ref(false)

// Open the Details pop-up window
const openDetailShow = () => {
  detailShow.value = true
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

// Open Details
const getDetails = async (row) => {
  // Open the pop-up window
  formData.value = row
  openDetailShow() 
}


const enterDialog = async () => {
  elFormRef.value?.validate(async (valid) => {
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
