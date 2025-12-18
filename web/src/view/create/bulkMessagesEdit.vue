<template>
  <div>
    <h2>Bulk messages </h2>
    [ BatchSN: {{ batchSN }} ]
    <el-table ref="multipleTable" style="width: 100%" tooltip-effect="dark" :data="tableData" row-key="ID">
      <el-table-column align="left" label="ID" prop="ID" width="60" />
      <el-table-column align="left" label="Company name" prop="companyName" width="150" />
      <el-table-column align="left" label="Company website" prop="companyWebsite" width="230" />
      <el-table-column align="left" label="Industry" prop="industry" width="120" />
      <el-table-column align="left" label="Location" prop="location" width="120" />
      <el-table-column align="left" label="Owner name" prop="ownerName" width="120" />
      <el-table-column align="left" label="Owner info" prop="ownerInfo" width="120" />
      <el-table-column align="left" label="Template Name" prop="templateName" width="150" />
      <el-table-column align="left" label="Status" prop="status" width="220">
        <template #default="scope">
          <el-tag v-if="batchDetail.status === 1 && scope.row.status === 0" type="info">Data searching and analyzing
          </el-tag>
          <el-tag v-else-if="scope.row.status === 0" type="info">New</el-tag>
          <el-tag v-else-if="scope.row.status === 1" type="info">Highlights analyzing</el-tag>
          <el-tag v-else-if="scope.row.status === 2" type="success">Highlights extracted</el-tag>
        </template>
      </el-table-column>
      <el-table-column align="left" label="Actions" min-width="120">
        <template #default="scope">
          <el-button type="primary" plain size="small" class="table-button"
            @click="editItemFunc(scope.row)">open</el-button>
          <!-- <el-button type="primary" link @click="deleteRow(scope)">Delete</el-button> -->
        </template>
      </el-table-column>
    </el-table>
    <div class="flex justify-between">
      <div class="flex justify-end mt-[28px]">
        <el-button class="rounded-[45px]" :disabled="batchDetail.status != 0" type="primary" @click="batchAnalyze">Batch
          Analyze</el-button>
        <el-button class="rounded-[45px]" :disabled="batchDetail.status < 1" type="primary" @click="batchGenerate">Batch
          Generate</el-button>
        <el-button class="rounded-[45px]" type="primary" plain @click="back">Cancel</el-button>
      </div>
      <el-pagination layout="total, prev, pager, next, jumper" :current-page="page" :page-size="pageSize"
        :page-sizes="[10, 30, 50, 100]" :total="total" @current-change="handleCurrentChange"
        @size-change="handleSizeChange" />
    </div>

    <el-dialog v-model="dialogFormVisible" :before-close="closeDialog" :title="type === 'create' ? 'Add' : 'Modify'"
      destroy-on-close>
      <el-scrollbar height="500px">
        <el-form ref="elFormRef" :model="formData" label-position="top" :rules="rule" label-width="80px">
          <el-form-item prop="highlights">

            <span class="text-[#c2c2c2] flex justify-between w-full">
              <div>Choose Highlights</div>
              <el-button size="small" type="primary" plain @click="applyToAll">Apply to all</el-button>
            </span>
            <el-scrollbar :always="true" height="300px"
              class="pt-4  border border-solid border-[#D0D0D0] w-full rounded">
              <el-checkbox-group v-model="formData.highlights">

                <el-collapse v-if="highlights.company_basic_information" class="ml-4 mr-4"
                  style="--el-collapse-border-color: white">
                  <el-collapse-item>
                    <template #title class="">
                      <div class="flex items-center">
                        <el-checkbox label="Company Basic Information" value="company_basic_information"
                          @click.stop.native="() => { }" />
                      </div>
                    </template>
                    <div class="ml-6">
                      <VueMarkdown :source="highlights.company_basic_information" />
                    </div>
                  </el-collapse-item>
                </el-collapse>

                <el-collapse v-if="highlights.company_advanced_information" class="ml-4 mr-4"
                  style="--el-collapse-border-color: white">
                  <el-collapse-item>
                    <template #title>
                      <div class="">
                        <el-checkbox label="Company Advanced Information" value="company_advanced_information"
                          @click.stop.native="() => { }" />
                      </div>
                    </template>
                    <div class="ml-6">
                      <VueMarkdown :source="highlights.company_advanced_information" />
                    </div>
                  </el-collapse-item>
                </el-collapse>

                <el-collapse v-if="highlights.user_basic_information" class="ml-4 mr-4"
                  style="--el-collapse-border-color: white">
                  <el-collapse-item>
                    <template #title class="">
                      <div class="border-0">
                        <el-checkbox label="user_basic_information" value="user_basic_information"
                          @click.stop.native="() => { }">
                          User Basic Information
                        </el-checkbox>
                      </div>
                    </template>
                    <div class="ml-6">
                      <VueMarkdown :source="highlights.user_basic_information" />
                    </div>
                  </el-collapse-item>
                </el-collapse>

                <el-collapse v-if="highlights.user_extensive_information" class="ml-4 mr-4"
                  style="--el-collapse-border-color: white">
                  <el-collapse-item>
                    <template #title class="">
                      <div class="border-0">
                        <el-checkbox label="user_extensive_information" value="user_extensive_information"
                          @click.stop.native="() => { }">
                          User Extensive Information
                        </el-checkbox>
                      </div>
                    </template>
                    <div class="ml-6">
                      <VueMarkdown :source="highlights.user_extensive_information" />
                    </div>
                  </el-collapse-item>
                </el-collapse>

                <!-- <div
                v-for="(item, index) in highlights"
                :key="index"
                class="mt-2 ml-2"
              >
                <el-collapse class="ml-4" style="--el-collapse-border-color: white">
                  <el-collapse-item name="1">
                    <template #title class="">
                      <div class="border-0">
                            <el-checkbox
                            :label="index"
                            :value="index"
                            class="block"
                          >
                            {{ index.replace(/_/g, " ") }}
                          </el-checkbox> 
                      </div>
                    
                    </template>
                    <div  class="ml-6">
                      <VueMarkdown :source="item" />
                    </div>
                  </el-collapse-item>
                </el-collapse>
              </div> -->

                <!-- <div class="mt-4 ml-4" v-for="item in highlights">
                  <el-checkbox :label="item.label" :value="item.ID" class="block">
                    {{ item.label }}
                  </el-checkbox>
                  <el-collapse class="ml-4">
                  <el-collapse-item name="1">
                    <template #title>
                      <span class="block ml-6 truncate ">{{ item.extend2 }}</span>
                    </template>
                    <div class="ml-6">
                      <VueMarkdown :source="item.extend2" />
                    </div>
                  </el-collapse-item>
                </el-collapse>
                </div> -->
              </el-checkbox-group>
            </el-scrollbar>
          </el-form-item>
          <el-form-item prop="style" class="mt-8">
            <template #label>
              <span class="text-[#c2c2c2]">
                Choose a style from library
              </span>
            </template>
            <el-select v-model="formData.style" placeholder="Select" size="small" style="width: 240px">
              <el-option v-for="item in styleList" :key="item.ID" :label="item.title" :value="item.ID" />
            </el-select>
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

  </div>
</template>

<script setup>
import {
  findContentBatchForSn,
  submitBatch
} from '@/api/contentBatch'

import {
  deleteContentCenter,
  deleteContentCenterByIds,
  updateContentCenter,
  applyToAllBatch,
  getContentCenterListUser
} from '@/api/adminContentCenter'

import {
  getStyleLibraryListForUser
} from '@/api/adminStyleLibrary'

import {
  requestAnalyzeText, requestHighlights
} from '@/api/ai'

import { getDictFunc, formatDate, formatBoolean, filterDict, ReturnArrImg, onDownloadFile } from '@/utils/format'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ref, reactive } from 'vue'

import VueMarkdown from 'vue-markdown-render'
import { useBtnAuth } from '@/utils/btnAuth'
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()
const batchSN = ref('')
const batchDetail = ref({})

const searchInfo = ref({
  keyword: '',
  batchSN: '',
})

const formData = ref({
  id: 0,
  uid: 0,
  companyName: '',
  industry: '',
  location: '',
  ownerInfo: '',
  highlights: [],
  style: 0,
  generatedContent: '',
})

const rule = reactive({
})


const elFormRef = ref()
const page = ref(1)
const batchCount = ref(0)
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

const init = () => {
  batchSN.value = route.params.batchSN
  let tmp = searchInfo.value
  tmp.batchSN = route.params.batchSN
  searchInfo.value = tmp
  findContentBatchDetail()
  setInterval(function () {
    let count = tableData.value.filter(item => item.status === 2).length;
    if (batchDetail.value.status === 1 && count !== tableData.value.length) {
      getTableData()
    }
  }, 2000);
}

const findContentBatchDetail = async () => {
  await findContentBatchForSn({ batchSn: batchSN.value }).then(res => {
    batchDetail.value = res.data.recontentBatch
  })
}

const getTableData = async () => {
  const table = await getContentCenterListUser(
    { page: page.value, pageSize: pageSize.value, ...searchInfo.value },
    true // donNotShowLoading
  )
  if (table.code === 0) {
    tableData.value = table.data.list
    total.value = table.data.total
    page.value = table.data.page
    batchCount.value = table.data.batchCount
    pageSize.value = table.data.pageSize
  }
}

init()
getTableData()

const multipleSelection = ref([])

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

const editItemFunc = async (row) => {
  if (row.analyzeText === '') {
    await requestAnalyzeText({ id: row.ID })
  }
  type.value = 'update'
  let item = row
  if (item.style === 0) {
    item.style = styleId.value
  }
  if (!item.highlights) {
    item.highlights = []
  }
  formData.value = item
  let res3 = await requestHighlights({ id: row.ID })
  if (res3.code === 0) {
    highlights.value = res3.data.highlights
    dialogFormVisible.value = true
  }
}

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
    highlights: [],
    ownerInfo: '',
    generatedContent: '',
  }
}

const enterDialog = async () => {
  elFormRef.value?.validate(async (valid) => {
    if (!valid) return
    let item = formData.value
    let res = await updateContentCenter(item)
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

const batchAnalyze = async () => {
  let res = await submitBatch({ batchSN: batchSN.value, scene: "analyze" })
  if (res.code === 0) {
    ElMessage({
      type: 'success',
      message: 'Starting asynchronous analysis'
    })
    findContentBatchDetail()
  }
}

const batchGenerate = async () => {
  let res = await submitBatch({ batchSN: batchSN.value, scene: "submit" })
  if (res.code === 0) {
    ElMessage({
      type: 'success',
      message: 'Batch Confirmed successful'
    })
    router.push({ name: 'batchList', replace: true })
  }
}

const back = () => {
  router.go(-1)
}

const styleList = ref([])
const highlights = ref([])
const styleId = ref(0)


const getStyleData = async () => {
  const table = await getStyleLibraryListForUser({ page: 1, pageSize: 999 })
  if (table.code === 0) {
    styleList.value = table.data.list
    styleId.value = table.data.list[0].ID
  }
}
getStyleData()

const applyToAll = async () => {
  console.log('applyToAll',formData.value.highlights)
  let res = await applyToAllBatch({ batchSN: batchSN.value, highlights: formData.value.highlights })
  if (res.code === 0) {
    ElMessage({
      type: 'success',
      message: 'Apply to all successful'
    })
    getTableData()
  }
}

</script>
