<template>
  <div>
    <div class="flex items-center justify-center h-[80vh]">
      <div>
        <div class="flex items-center justify-center">
          <el-upload class="w-[450px]" :auto-upload="false" accept="text/csv" drag v-model:file-list="fileList">
            <el-icon class="el-icon--upload"><upload-filled /></el-icon>
            <div class="text-base el-upload__text" style="pointer-events: auto;">
              <div class="flex justify-center">Drag and drop, or click here to upload.</div>
              <div class="flex justify-center">Use only CSV file of given template.</div>
              <div class="flex justify-center">The template can be downloaded <span class="ml-1 font-bold text-[#533A93]" @click.stop="downloadTemplateCSV"> here</span>.</div>
            </div>
          </el-upload>
        </div>
        <div class="flex justify-center">
          <el-upload v-model:file-list="fileList" :show-file-list="false" accept="text/csv" :auto-upload="false">
            <el-button type="primary" class="p-8 m-1 rounded-[45px] w-64">Upload</el-button>
          </el-upload>
          <el-button class="p-8 m-1 rounded-[45px] w-64" type="primary" plain @click="extract">Extract</el-button>
        </div>
      </div>
    </div>
  </div>
</template>
<script setup>

import {
  downloadTemplate,
  createContentBatchUser
} from '@/api/contentBatch'

// Import all formatting tools, please keep as needed
import { getDictFunc, formatDate, formatBoolean, filterDict, ReturnArrImg, onDownloadFile } from '@/utils/format'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ref, reactive } from 'vue'
import Papa from 'papaparse';
import { useRouter, useRoute } from 'vue-router'

// import templateCsv from '@/assets/presearcher-template.csv'


defineOptions({
  name: 'BulkMessages'
})

const router = useRouter()

const fileList = ref([])
// ============== Table control section ends ===============

const extract = async () => {
  if (fileList.value.length <= 0) {
    ElMessage({ type: 'error', message: 'Please upload a CSV file first' })
    return
  }
  console.log('fileList', fileList.value[0])
  if (fileList.value[0]) {
    let params = new FormData()
    params.append('file', fileList.value[0].raw)
    let resp = await createContentBatchUser(params)
    console.log('resp', resp)
    if (resp.code === 0) {
      router.push({name:'bulkMessagesEdit', replace: true , params: {
        batchSN: resp.data.batchSN
      }})
    }
  }
}

const downloadTemplateCSV = async()=>{
  const response = await downloadTemplate({})
  const blob = new Blob([response.data], { type: response.headers['content-type'] });
  const link = document.createElement('a');
  const url = URL.createObjectURL(blob);
  link.href = url;
  link.setAttribute('download', `template-`+new Date().getTime()+`.csv`);
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(url);
}

</script>

<style></style>
