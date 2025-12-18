<template>
  <div>
    <div class="gva-search-box">
      <el-form
        :inline="true"
        :model="searchInfo"
      >
        <el-form-item label="Request Method">
          <el-input
            v-model="searchInfo.method"
            placeholder="Search Condition"
          />
        </el-form-item>
        <el-form-item label="Request Path">
          <el-input
            v-model="searchInfo.path"
            placeholder="Search Condition"
          />
        </el-form-item>
        <el-form-item label="Result Status Code">
          <el-input
            v-model="searchInfo.status"
            placeholder="Search Condition"
          />
        </el-form-item>
        <el-form-item>
          <el-button
            type="primary"
            icon="search"
            @click="onSubmit"
          >Search</el-button>
          <el-button
            icon="refresh"
            @click="onReset"
          >Reset</el-button>
        </el-form-item>
      </el-form>
    </div>
    <div class="gva-table-box">
      <div class="gva-btn-list">
        <!-- Deletion confirmation popover -->
        <el-popover
          v-model="deleteVisible"
          placement="top"
          width="160"
        >
          <p>Are you sure you want to delete it?</p>
          <div style="text-align: right; margin-top: 8px;">
            <el-button
              type="primary"
              link
              @click="deleteVisible = false"
            >Cancel</el-button>
            <el-button
              type="primary"
              @click="onDelete"
            >Confirm</el-button>
          </div>
          <template #reference>
            <el-button
              icon="delete"
              style="margin-left: 10px;"
              :disabled="!multipleSelection.length"
              @click="deleteVisible = true"
            >Delete</el-button>
          </template>
        </el-popover>
      </div>
      <!-- Table for displaying data -->
      <el-table
        ref="multipleTable"
        :data="tableData"
        style="width: 100%"
        tooltip-effect="dark"
        row-key="ID"
        @selection-change="handleSelectionChange"
      >
        <!-- Selection column -->
        <el-table-column
          align="left"
          type="selection"
          width="55"
        />
        <!-- Operator information column -->
        <el-table-column
          align="left"
          label="Operator"
          width="180"
        >
          <template #default="scope">
            <div>{{ scope.row.user.userName }}({{ scope.row.user.nickName }})</div>
          </template>
        </el-table-column>
        <!-- Date column -->
        <el-table-column
          align="left"
          label="Date"
          width="180"
        >
          <template #default="scope">{{ formatDate(scope.row.CreatedAt) }}</template>
        </el-table-column>
        <!-- Status code column -->
        <el-table-column
          align="left"
          label="Status Code"
          prop="status"
          width="120"
        >
          <template #default="scope">
            <div>
              <el-tag type="success">{{ scope.row.status }}</el-tag>
            </div>
          </template>
        </el-table-column>
        <!-- Request IP column -->
        <el-table-column
          align="left"
          label="Request IP"
          prop="ip"
          width="120"
        />
        <!-- Request method column -->
        <el-table-column
          align="left"
          label="Request Method"
          prop="method"
          width="160"
        />
        <!-- Request path column -->
        <el-table-column
          align="left"
          label="Request Path"
          prop="path"
          width="240"
        />
        <!-- Request body column with popover on click -->
        <el-table-column
          align="left"
          label="Request"
          prop="path"
          width="80"
        >
          <template #default="scope">
            <div>
              <el-popover
                v-if="scope.row.body"
                placement="left-start"
                trigger="click"
              >
                <div class="popover-box">
                  <pre>{{ fmtBody(scope.row.body) }}</pre>
                </div>
                <template #reference>
                  <el-icon style="cursor: pointer;"><warning /></el-icon>
                </template>
              </el-popover>
              <span v-else>None</span>
            </div>
          </template>
        </el-table-column>
        <!-- Response body column with popover on click -->
        <el-table-column
          align="left"
          label="Response"
          prop="path"
          width="100"
        >
          <template #default="scope">
            <div>
              <el-popover
                v-if="scope.row.resp"
                placement="left-start"
                trigger="click"
              >
                <div class="popover-box">
                  <pre>{{ fmtBody(scope.row.resp) }}</pre>
                </div>
                <template #reference>
                  <el-icon style="cursor: pointer;"><warning /></el-icon>
                </template>
              </el-popover>
              <span v-else>None</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column
          align="left"
          label="Latency"
          prop="latency"
          width="160"
        >
        <template #default="scope">
          {{  (scope.row.latency/1000/1000).toFixed(3) }}ms
        </template>
        </el-table-column>

        <!-- Operations column with delete confirmation -->
        <el-table-column
          align="left"
          label="Operations"
        >
          <template #default="scope">
            <el-popover
              v-model="scope.row.visible"
              placement="top"
              width="240"
            >
              <p>Are you sure you want to delete it?</p>
              <div style="text-align: right; margin-top: 8px;">
                <el-button
                  type="primary"
                  link
                  @click="scope.row.visible = false"
                >Cancel</el-button>
                <el-button
                  type="primary"
                  @click="deleteSysOperationRecordFunc(scope.row)"
                >Confirm</el-button>
              </div>
              <template #reference>
                <el-button
                  icon="delete"
                  type="primary"
                  link
                  @click="scope.row.visible = true"
                >Delete</el-button>
              </template>
            </el-popover>
          </template>
        </el-table-column>
      </el-table>
      <!-- Pagination component -->
      <div class="gva-pagination">
        <el-pagination
          :current-page="page"
          :page-size="pageSize"
          :page-sizes="[10, 30, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @current-change="handleCurrentChange"
          @size-change="handleSizeChange"
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import {
  deleteSysOperationRecord,
  getSysOperationRecordList,
  deleteSysOperationRecordByIds
} from '@/api/sysOperationRecord' // Replace with actual API address
import { formatDate } from '@/utils/format'
import { ref } from 'vue'
import { ElMessage } from 'element-plus'

defineOptions({
  name: 'SysOperationRecord'
})

// Reactive references for pagination
const page = ref(1)
const total = ref(0)
const pageSize = ref(10)
const tableData = ref([])
const searchInfo = ref({})

// Reset search conditions to default
const onReset = () => {
  searchInfo.value = {}
}

// Frontend method for conditional search
const onSubmit = () => {
  page.value = 1
  pageSize.value = 10
  if (searchInfo.value.status === '') {
    searchInfo.value.status = null
  }
  getTableData()
}

// Handle size change for pagination
const handleSizeChange = (val) => {
  pageSize.value = val
  getTableData()
}

// Handle current page change for pagination
const handleCurrentChange = (val) => {
  page.value = val
  getTableData()
}

// Asynchronous function to get table data
const getTableData = async() => {
  const table = await getSysOperationRecordList({
    page: page.value,
    pageSize: pageSize.value,
    ...searchInfo.value,
  })
  if (table.code === 0) {
    tableData.value = table.data.list
    total.value = table.data.total
    page.value = table.data.page
    pageSize.value = table.data.pageSize
  }
}

getTableData()

// Reactive reference for delete confirmation visibility
const deleteVisible = ref(false)
// Reactive reference for multiple selection in table
const multipleSelection = ref([])
// Handle selection change in table
const handleSelectionChange = (val) => {
  multipleSelection.value = val
}

// Asynchronous function to delete selected records
const onDelete = async() => {
  const ids = []
  multipleSelection.value &&
        multipleSelection.value.forEach(item => {
          ids.push(item.ID)
        })
  const res = await deleteSysOperationRecordByIds({ ids })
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

// Asynchronous function to delete a single record
const deleteSysOperationRecordFunc = async(row) => {
  row.visible = false
  const res = await deleteSysOperationRecord({ ID: row.ID })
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

// Function to format the body of a request or response
const fmtBody = (value) => {
  try {
    return JSON.parse(value)
  } catch (err) {
    return value
  }
}
</script>

<style lang="scss">
.table-expand {
  padding-left: 60px;
  font-size: 0;
  label {
    width: 90px;
    color: #99a9bf;
    .el-form-item {
      margin-right: 0;
      margin-bottom: 0;
      width: 50%;
    }
  }
}
.popover-box {
  background: #112435;
  color: #f08047;
  height: 600px;
  width: 420px;
  overflow: auto;
}
.popover-box::-webkit-scrollbar {
  display: none; /* Chrome Safari */
}
</style>
