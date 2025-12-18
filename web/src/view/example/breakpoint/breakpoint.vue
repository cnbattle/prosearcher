<template>
  <div class="break-point">
    <div class="gva-table-box">
      <el-divider content-position="left">Large File Upload</el-divider>
      <form
        id="fileForm"
        method="post"
      >
        <div
          class="fileUpload"
          @click="inputChange"
        >
          Select File
          <input
            v-show="false"
            id="file"
            ref="FileInput"
            multiple="multiple"
            type="file"
            @change="choseFile"
          >
        </div>
      </form>
      <el-button
        :disabled="limitFileSize"
        type="primary"
        class="uploadBtn"
        @click="getFile"
      >Upload File</el-button>
      <div class="el-upload__tip">Please upload files not exceeding 5MB</div>
      <div class="list">
        <transition
          name="list"
          tag="p"
        >
          <div
            v-if="file"
            class="list-item"
          >
            <el-icon>
              <document />
            </el-icon>
            <span>{{ file.name }}</span>
            <span class="percentage">{{ percentage }}%</span>
            <el-progress
              :show-text="false"
              :text-inside="false"
              :stroke-width="2"
              :percentage="percentage"
            />
          </div>
        </transition>
      </div>
    </div>
  </div>
</template>

<script setup>
import SparkMD5 from 'spark-md5'
import {
  findFile,
  breakpointContinueFinish,
  removeChunk,
  breakpointContinue
} from '@/api/breakpoint'
import { ref, watch } from 'vue'
import { ElMessage } from 'element-plus'

defineOptions({
  name: 'BreakPointUpload'
})

const file = ref(null)
const fileMd5 = ref('')
const formDataList = ref([])
const waitUpLoad = ref([])
const waitNum = ref(NaN)
const limitFileSize = ref(false)
const percentage = ref(0)
const percentageFlag = ref(true)

// Function to select file
const choseFile = async(e) => {
  const fileR = new FileReader()
  const fileInput = e.target.files[0]
  const maxSize = 5 * 1024 * 1024
  file.value = fileInput
  percentage.value = 0
  if (file.value.size < maxSize) {
    fileR.readAsArrayBuffer(file.value)
    fileR.onload = async e => {
      const blob = e.target.result
      const spark = new SparkMD5.ArrayBuffer()
      spark.append(blob)
      fileMd5.value = spark.end()
      const FileSliceCap = 1 * 1024 * 1024
      let start = 0
      let end = 0
      let i = 0
      formDataList.value = []
      while (end < file.value.size) {
        start = i * FileSliceCap
        end = (i + 1) * FileSliceCap
        var fileSlice = file.value.slice(start, end)
        const formData = new window.FormData()
        formData.append('fileMd5', fileMd5.value)
        formData.append('file', fileSlice)
        formData.append('chunkNumber', i)
        formData.append('fileName', file.value.name)
        formDataList.value.push({ key: i, formData })
        i++
      }
      const params = {
        fileName: file.value.name,
        fileMd5: fileMd5.value,
        chunkTotal: formDataList.value.length
      }
      const res = await findFile(params)
      const finishList = res.data.file.ExaFileChunk
      const IsFinish = res.data.file.IsFinish
      if (!IsFinish) {
        waitUpLoad.value = formDataList.value.filter(all => {
          return !(finishList && finishList.some(fi => fi.FileChunkNumber === all.key))
        })
      } else {
        waitUpLoad.value = []
        ElMessage.success('File has been instantly transferred')
      }
      waitNum.value = waitUpLoad.value.length
    }
  } else {
    limitFileSize.value = true
    ElMessage('Please upload a file smaller than 5MB')
  }
}

const getFile = () => {
  // Confirm button
  if (file.value === null) {
    ElMessage('Please upload a file first')
    return
  }
  if (percentage.value === 100) {
    percentageFlag.value = false
  }
  sliceFile() // Upload slices
}

const sliceFile = () => {
  waitUpLoad.value &&
        waitUpLoad.value.forEach(item => {
          // Slices that need to be uploaded
          item.formData.append('chunkTotal', formDataList.value.length) // Carry the total number of slices to the backend, it's always useful
          const fileR = new FileReader() // Same function as above
          const fileF = item.formData.get('file')
          fileR.readAsArrayBuffer(fileF)
          fileR.onload = e => {
            const spark = new SparkMD5.ArrayBuffer()
            spark.append(e.target.result)
            item.formData.append('chunkMd5', spark.end()) // Get the MD5 of the current slice, the backend uses it to verify the integrity of the slice
            upLoadFileSlice(item)
          }
        })
}

watch(() => waitNum.value, () => { percentage.value = Math.floor(((formDataList.value.length - waitNum.value) / formDataList.value.length) * 100) })

const upLoadFileSlice = async(item) => {
  // Slice upload
  const fileRe = await breakpointContinue(item.formData)
  if (fileRe.code !== 0) {
    return
  }
  waitNum.value-- // Increase percentage
  if (waitNum.value === 0) {
    // After the slices are finished, synthesize the file
    const params = {
      fileName: file.value.name,
      fileMd5: fileMd5.value
    }
    const res = await breakpointContinueFinish(params)
    if (res.code === 0) {
      // After synthesizing the file, delete the cached slices
      const params = {
        fileName: file.value.name,
        fileMd5: fileMd5.value,
        filePath: res.data.filePath,
      }
      ElMessage.success('Upload successful')
      await removeChunk(params)
    }
  }
}

const FileInput = ref(null)
const inputChange = () => {
  FileInput.value.dispatchEvent(new MouseEvent('click'))
}
</script>

<style lang='scss' scoped>
h3 {
  margin: 40px 0 0;
}
ul {
  list-style-type: none;
  padding: 0;
}
li {
  display: inline-block;
  margin: 0 10px;
}
a {
  color: #42b983;
}
#fileForm{
  display: inline-block;
}
.fileUpload{
  padding: 3px 10px;
  font-size: 12px;
  height: 20px;
  line-height: 20px;
  position: relative;
  cursor: pointer;
  color: #000;
  border: 1px solid #c1c1c1;
  border-radius: 4px;
  overflow: hidden;
  display: inline-block;
  input{
    position: absolute;
    font-size: 100px;
    right: 0;
    top: 0;
    opacity: 0;
    cursor: pointer;
  }
}
.fileName{
  display: inline-block;
  vertical-align: top;
  margin: 6px 15px 0 15px;
}
.uploadBtn{
  position: relative;
  top: -10px;
  margin-left: 15px;
}
.tips{
  margin-top: 30px;
  font-size: 14px;
  font-weight: 400;
  color: #606266;
}
.el-divider{
  margin: 0 0 30px 0;
}
.list{
  margin-top:15px;
}
.list-item {
  display: block;
  margin-right: 10px;
  color: #606266;
  line-height: 25px;
  margin-bottom: 5px;
  width: 40%;
  .percentage{
    float: right;
  }
}
.list-enter-active, .list-leave-active {
  transition: all 1s;
}
.list-enter, .list-leave-to
/* .list-leave-active for below version 2.1.8 */ {
  opacity: 0;
  transform: translateY(-30px);
}
</style>
