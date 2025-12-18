<template>
  <div>
    <div class="gva-table-box">
      <el-table ref="multipleTable" style="width: 100%" tooltip-effect="dark" :data="tableData" row-key="ID"
        @selection-change="handleSelectionChange">
        <el-table-column align="left" label="Request ID" prop="ID" width="120" />
        <el-table-column align="left" label="Request time" width="180">
          <template #default="scope">{{ formatDate(scope.row.CreatedAt) }}</template>
        </el-table-column>
        <el-table-column align="left" label="User ID" prop="uid" width="120" />
        <el-table-column align="left" label="Scene" prop="scene" width="120" />
        <el-table-column align="left" label="Model" prop="model" width="360" />
        <el-table-column align="left" label="Prompts" prop="prompts" width="100">
          <template #default="scope">
            <div>
              <el-popover v-if="scope.row.prompts" placement="left-start" trigger="click">
                <div class="popover-box">
                  <pre>{{ (scope.row.prompts) }}</pre>
                </div>
                <template #reference>
                  <el-icon style="cursor: pointer;">
                    <warning />
                  </el-icon>
                </template>
              </el-popover>
              <span v-else>None</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column align="left" label="Request" prop="body" width="100">
          <template #default="scope">
            <div>
              <el-popover v-if="scope.row.body" placement="left-start" trigger="click">
                <div class="popover-box">
                  <pre>{{ fmtBody(scope.row.body) }}</pre>
                </div>
                <template #reference>
                  <el-icon style="cursor: pointer;">
                    <warning />
                  </el-icon>
                </template>
              </el-popover>
              <span v-else>None</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column align="left" label="Response" prop="resp" width="100">
          <template #default="scope">
            <div>
              <el-popover v-if="scope.row.resp" placement="left-start" trigger="click">
                <div class="popover-box">
                  <pre>{{ fmtBody(scope.row.resp) }}</pre>
                </div>
                <template #reference>
                  <el-icon style="cursor: pointer;">
                    <warning />
                  </el-icon>
                </template>
              </el-popover>
              <span v-else>None</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column align="left" label="Actions" min-width="120">
          <template #default="scope">
            <el-button type="primary" link class="table-button" @click="getDetails(scope.row)">
              View Details
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="gva-pagination">
        <el-pagination layout="total, sizes, prev, pager, next, jumper" :current-page="page" :page-size="pageSize"
          :page-sizes="[10, 30, 50, 100]" :total="total" @current-change="handleCurrentChange"
          @size-change="handleSizeChange" />
      </div>
    </div>

    <el-dialog v-model="detailShow" style="width: 800px" lock-scroll :before-close="closeDetailShow" title="View Details" destroy-on-close>
      <el-scrollbar height="550px">
        <el-descriptions column="1" border>
          <el-descriptions-item label="Request ID">
              {{ formData.ID }}
          </el-descriptions-item>
          <el-descriptions-item label="Request time">
            {{ formatDate(formData.CreatedAt) }}
          </el-descriptions-item>
          <el-descriptions-item label="User ID">
              {{ formData.uid }}
          </el-descriptions-item>
          <el-descriptions-item label="Model">
              {{ formData.model }}
          </el-descriptions-item>
          <el-descriptions-item label="Prompts">
              <pre class="detail-json">{{ fmtBody(formData.prompts) }}</pre>
          </el-descriptions-item>
          <el-descriptions-item label="Request">
             <pre class="detail-json">{{ fmtBody(formData.body) }}</pre>
          </el-descriptions-item>
          <el-descriptions-item label="Response">
            <pre class="detail-json">{{ fmtBody(formData.resp) }}</pre>
          </el-descriptions-item>
        </el-descriptions>
      </el-scrollbar>
    </el-dialog>
  </div>
</template>

<script setup>
import {
  getAiRequestLogList
} from '@/api/aiRequestLog'

// Import all the formatting tools. Please keep them as needed.
import { getDictFunc, formatDate, formatBoolean, filterDict, ReturnArrImg, onDownloadFile } from '@/utils/format'
import { ref } from 'vue'

defineOptions({
  name: 'AiRequestLog'
})

const page = ref(1)
const total = ref(0)
const pageSize = ref(10)
const tableData = ref([])
const searchInfo = ref({})

const handleSizeChange = (val) => {
  pageSize.value = val
  getTableData()
}

const handleCurrentChange = (val) => {
  page.value = val
  getTableData()
}

const getTableData = async () => {
  const table = await getAiRequestLogList({ page: page.value, pageSize: pageSize.value, ...searchInfo.value })
  if (table.code === 0) {
    tableData.value = table.data.list
    total.value = table.data.total
    page.value = table.data.page
    pageSize.value = table.data.pageSize
  }
}

getTableData()

const fmtBody = (value) => {
  try {
    return JSON.parse(value)
  } catch (err) {
    return value
  }
}

const formData = ref({})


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

const getDetails = async (row) => {
  // Open the pop-up window
  formData.value = row
  openDetailShow() 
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
  width: 600px;
  overflow: auto;

  pre {
    padding: 10px;
    white-space: pre-wrap;
    white-space: -moz-pre-wrap;
    white-space: -pre-wrap;
    white-space: -o-pre-wrap;
    word-wrap: break-word;
  }
}

.popover-box::-webkit-scrollbar {
  display: none;
}
.detail-json{

  overflow: auto;

  padding: 10px;
  background: #112435;
  color: #f08047;
    white-space: pre-wrap;
    white-space: -moz-pre-wrap;
    white-space: -pre-wrap;
    white-space: -o-pre-wrap;
    word-wrap: break-word;

}
</style>
