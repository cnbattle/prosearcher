<template>
  <div>
    <div class="gva-table-box">
      <el-table ref="multipleTable" style="width: 100%" tooltip-effect="dark" :data="tableData" row-key="ID"
        @selection-change="handleSelectionChange">
        <el-table-column align="left" label="Batch SN" prop="batchSn" width="270" />
        <el-table-column align="left" label="FileName" prop="filename" />
        <el-table-column align="left" label="Job Num" prop="jobNum" width="120" />
        <el-table-column align="left" label="Status" prop="status" width="210">
        
          <template #default="scope">
            <el-tag v-if="scope.row.status === 0" type="info">to be confirmed</el-tag>
            <el-tag v-if="scope.row.status === 1" type="info">Data searching and analyzing</el-tag> 
            <el-tag v-if="scope.row.status === 2" type="warning ">in the queue</el-tag> 
            <el-tag v-if="scope.row.status === 3" type="success">finish</el-tag> 
          </template>
        </el-table-column>
        <el-table-column align="left" label="Action" min-width="120">
          <template #default="scope">
            <el-button v-if="scope.row.status === 0 || scope.row.status === 1" type="primary" link class="table-button"
              @click="updateContentBatchFunc(scope.row)">Go ahead</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="gva-pagination">
        <el-pagination layout="total, prev, pager, next, jumper" :current-page="page" :page-size="pageSize"
          :page-sizes="[10, 30, 50, 100]" :total="total" @current-change="handleCurrentChange"
          @size-change="handleSizeChange" />
      </div>
    </div>
  </div>
</template>

<script setup>
import {
  deleteContentBatch,
  getContentBatchList
} from '@/api/contentBatch'

// Import all formatting tools as needed
import { getDictFunc, formatDate, formatBoolean, filterDict, ReturnArrImg, onDownloadFile } from '@/utils/format'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ref, reactive } from 'vue'
import { useRoute, useRouter } from 'vue-router'


defineOptions({
  name: 'ContentBatch'
})

const router = useRouter()

// =========== Table control section ===========

const page = ref(1)
const total = ref(0)
const pageSize = ref(10)
const tableData = ref([])
const searchInfo = ref({})

// Pagination
const handleSizeChange = (val) => {
  pageSize.value = val
  getTableData()
}

// Change page size
const handleCurrentChange = (val) => {
  page.value = val
  getTableData()
}

setInterval(function () {
    let count = tableData.value.filter(item => item.status === 2).length; 
    if(count >0){
      getTableData()
    }
  }, 2000);

// Query
const getTableData = async () => {
  const table = await getContentBatchList({ page: page.value, pageSize: pageSize.value, ...searchInfo.value })
  if (table.code === 0) {
    tableData.value = table.data.list
    total.value = table.data.total
    page.value = table.data.page
    pageSize.value = table.data.pageSize
  }
}

getTableData()

// ============== End of table control section ===============

// Get the required dictionary (may be empty) as needed
const setOptions = async () => {
}

// Get the required dictionary (may be empty) as needed
setOptions()

// Multiple selection data
const multipleSelection = ref([])
// Multiple selection
const handleSelectionChange = (val) => {
  multipleSelection.value = val
}

// Delete row
const deleteRow = (row) => {
  ElMessageBox.confirm('Are you sure you want to delete?', 'Prompt', {
    confirmButtonText: 'Confirm',
    cancelButtonText: 'Cancel',
    type: 'warning'
  }).then(() => {
    deleteContentBatchFunc(row)
  })
}

// Update row
const updateContentBatchFunc = async (row) => {
  router.push({
    name: 'bulkMessagesEdit', replace: true, params: {
      batchSN: row.batchSn
    }
  })
}

// Delete row
const deleteContentBatchFunc = async (row) => {
  const res = await deleteContentBatch({ ID: row.ID })
  if (res.code === 0) {
    ElMessage({
      type: 'success',
      message: 'Deleted successfully'
    })
    if (tableData.value.length === 1 && page.value > 1) {
      page.value--
    }
    getTableData()
  }
}
</script>

<style></style>
