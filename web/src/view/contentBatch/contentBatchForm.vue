<template>
  <div>
    <div class="gva-form-box">
      <el-form :model="formData" ref="elFormRef" label-position="right" :rules="rule" label-width="80px">
        <el-form-item label="Batch Number:" prop="batchSn">
          <el-input v-model="formData.batchSn" :clearable="true" placeholder="Please enter the batch number" />
        </el-form-item>
        <el-form-item label="File Name:" prop="filename">
          <el-input v-model="formData.filename" :clearable="true" placeholder="Please enter the file name" />
        </el-form-item>
        <el-form-item label="Job Quantity:" prop="jobNum">
          <el-input v-model.number="formData.jobNum" :clearable="true" placeholder="Please enter the job quantity" />
        </el-form-item>
        <el-form-item label="Status:" prop="status">
          <el-input v-model.number="formData.status" :clearable="true" placeholder="Please enter the status" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="save">Save</el-button>
          <el-button type="primary" @click="back">Back</el-button>
        </el-form-item>
      </el-form>
    </div>
  </div>
</template>

<script setup>
import {
  createContentBatch,
  updateContentBatch,
  findContentBatch
} from '@/api/contentBatch'

defineOptions({
    name: 'ContentBatchForm'
})

// Automatically get dictionary
import { getDictFunc } from '@/utils/format'
import { useRoute, useRouter } from "vue-router"
import { ElMessage } from 'element-plus'
import { ref, reactive } from 'vue'

const route = useRoute()
const router = useRouter()

const type = ref('')
const formData = ref({
            batchSn: '',
            filename: '',
            jobNum: 0,
            status: 0,
        })
// Validation rules
const rule = reactive({
})

const elFormRef = ref()

// Initialization method
const init = async () => {
 // It is recommended to obtain the target data ID through the URL parameter and call the find method to perform the data operation, thereby determining whether the current page is create or update. The following is an example of using the ID as a URL parameter:
    if (route.query.id) {
      const res = await findContentBatch({ ID: route.query.id })
      if (res.code === 0) {
        formData.value = res.data.recontentBatch
        type.value = 'update'
      }
    } else {
      type.value = 'create'
    }
}

init()
// Save button
const save = async() => {
      elFormRef.value?.validate( async (valid) => {
         if (!valid) return
            let res
           switch (type.value) {
             case 'create':
               res = await createContentBatch(formData.value)
               break
             case 'update':
               res = await updateContentBatch(formData.value)
               break
             default:
               res = await createContentBatch(formData.value)
               break
           }
           if (res.code === 0) {
             ElMessage({
               type: 'success',
               message: 'success'
             })
           }
       })
}

// back button
const back = () => {
    router.go(-1)
}

</script>

<style>
</style>
