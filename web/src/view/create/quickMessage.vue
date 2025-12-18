<template>
  <div id="quickMessageID" class="flex justify-center">
    <div v-if="step === 0 || step === 1"
      class="relative w-2/5 p-12 border border-t-0 border-b-0 border-l-0 border-gray-200 border-solid border-1">
      <div class="text-[#c2c2c2] pb-6">Fill in these fields</div>
      <el-form ref="elFormRef" :model="formData" label-width="0" class="w-full">
        <el-form-item prop="companyName">
          <el-input v-model="formData.companyName" :clearable="true" placeholder="Company name (required)" />
        </el-form-item>
        <el-form-item prop="companyWebsite">
          <el-input v-model="formData.companyWebsite" :clearable="true" placeholder="Company website (required)" />
        </el-form-item>
        <el-form-item prop="ownerName">
          <el-input v-model="formData.ownerName" :clearable="true" placeholder="Owner Name (required)" />
        </el-form-item>
        <div class="w-full mb-4" v-if="formData.analyzeText">
          <el-scrollbar :height="formData.analyzeText ? '480px' : '100px'">
            <VueMarkdown :source="formData.analyzeText" />
            <h2 v-if="formData.informationSource">Information Source</h2>
            <VueMarkdown :source="formData.informationSource" />
          </el-scrollbar>
        </div>
      </el-form>

      <el-button class="absolute bottom-10 left-18" type="primary" @click="analyze">AI Analyze</el-button>

    </div>

    <div class="relative h-[680px] w-2/5 p-12"
      :class="step == 2 ? 'border border-t-0 border-b-0 border-l-0 border-gray-200 border-solid border-1' : ''">
      <div class="text-[#c2c2c2] pb-6 w-[400px]">AI analysis result</div>
      <!-- Highlights -->
      <el-form v-if="step == 1 || step == 2" ref="elFormRef2" :model="formData" class="w-full">
        <el-form-item prop="highlights">
          <el-scrollbar :always="true" :height="step == 1 ? '460px' : '340px'"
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
        <el-form-item prop="style" class="mt-2">
          <template #label>
            <span class="text-[#c2c2c2]">
              Choose a generrating template
            </span>
          </template>
          <el-select :empty-values="[null, undefined]" v-model="formData.templateName" placeholder="Select" size="small"
            style="width: 240px">
            <el-option v-for="item in generratingTemplateList" :key="item.title" :label="item.label"
              :value="item.title" />
          </el-select>
        </el-form-item>
        <div v-if="step === 2">
          <div class="text-[#c2c2c2] mb-4">
            Additional information / instruction
          </div>
          <el-form-item>
            <el-input v-model="formData.instruction" type="textarea" :autosize="{ minRows: 3, maxRows: 3 }"
              :clearable="true" :placeholder="instructionPlaceholder" />
          </el-form-item>
        </div>
      </el-form>

      <div v-if="step === 1" class="absolute bottom-16 right-16">
        <el-button type="primary" @click="generate">Generate</el-button>
        <el-button type="primary" plain @click="cancel(0)">Cancel</el-button>
      </div>
      <div v-if="step === 2" class="absolute bottom-10 left-12">
        <el-form-item>
          <el-button type="primary" @click="reGenerate">Generate</el-button>
          <el-button type="primary" plain @click="cancel(1)">Back</el-button>
        </el-form-item>
      </div>

    </div>
    <div v-if="step === 2" class="relative h-[680px] w-2/5 p-12">
      <div class="text-[#c2c2c2] pb-6">Generated Message</div>
      <div v-if="formData.generatedContent" class="items-end w-[600px]">
        <el-scrollbar>
          <VueMarkdown :source="formData.generatedContent" />
        </el-scrollbar>
      </div>

      <div class="absolute bottom-16 right-24">
        <el-button type="primary" @click="copy">Copy</el-button>
        <el-button type="primary" @click="save">Save</el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import {
  getStyleLibraryListForUser
} from '@/api/adminStyleLibrary'

import {
  createContentCenterUser
} from '@/api/adminContentCenter'

import {
  postAiPPLX, genMessage
} from '@/api/ai'

import {
  getGeneratingTemplateList
} from '@/api/generatingTemplate'

import { ElMessage, ElLoading } from 'element-plus'
import { ref, computed } from 'vue'
import VueMarkdown from 'vue-markdown-render'

import { useRouter } from 'vue-router'
const router = useRouter()

defineOptions({
  name: 'QuickMessage'
})

const step = ref(0)
const styleList = ref([])

const instructionPlaceholder = computed(() => {
  return `Example 1: limit the length to around 100 words.\nExample 2: be succinct and professional`;
});

const getStyleData = async () => {
  const table = await getStyleLibraryListForUser({ page: 1, pageSize: 999 })
  if (table.code === 0) {
    styleList.value = table.data.list
    const tmp = formData.value
    tmp.style = table.data.list[0].ID
    formData.value = tmp
  }
}
getStyleData()

const generratingTemplateList = ref([{
  label: 'No Template',
  title: '',
}])

const getGenerratingTemplateData = async () => {
  const table = await getGeneratingTemplateList({ page: 1, pageSize: 999, status: 1 })
  if (table.code === 0) {
    let tmp = table.data.list.map(obj => ({
      ...obj,
      label: obj.title
    }));
    generratingTemplateList.value = generratingTemplateList.value.concat(tmp)
    //const tmp = formData.value
    //tmp.templateName = table.data.list[0].title
    //formData.value = tmp
  }
}
getGenerratingTemplateData()

const formData = ref({
  companyName: '',
  companyWebsite: '',
  ownerName: '',
  analyzeText: ``,
  informationSource: ``,
  highlights: [],
  highlightsText: [],
  style: 0,
  templateName: '',
  instruction: '',
  generatedContent: '',
})

const resetFormData = () => {
  formData.value = {
    companyName: '',
    companyWebsite: '',
    ownerName: '',
    analyzeText: ``,
    highlights: [],
    highlightsText: {},
    style: 0,
    templateName: '',
    instruction: '',
    generatedContent: '',
  }
}

const highlights = ref({})

const analyze = async () => {
  if (formData.value.companyName == '') {
    ElMessage({ type: 'error', message: 'Please input a company name firstly' })
    return
  }
  let loading = ElLoading.service({
    target: document.querySelector('#quickMessageID'),
    fullscreen: false,
    text: 'Analyzing requested information...',
  });
  setTimeout(() => { loading.setText(`Searching and extracting data...`) }, 20000)
  setTimeout(() => { loading.setText(`Transforming and analyzing data...`) }, 40000)
  const resp = await postAiPPLX(formData.value)
  if (resp.code === 0) {
    const tmp = formData.value
    tmp.analyzeText = resp.data.analystText
    tmp.informationSource = resp.data.informationSource
    tmp.highlightsText = resp.data.highlights
    console.log('postAiPPLX', tmp)
    formData.value = tmp
    highlights.value = tmp.highlightsText
    step.value = 1
    loading.close()
  }
}

const generate = async () => {
  const tmp = formData.value
  const resp = await genMessage(tmp)
  if (resp.code === 0) {
    tmp.generatedContent = resp.data.resp
    formData.value = tmp
    step.value = 2
  }
}

const reGenerate = async () => {
  const tmp = formData.value
  const resp = await genMessage(tmp)
  if (resp.code === 0) {
    tmp.generatedContent = resp.data.resp
    formData.value = tmp
  }
}

const copy = () => {
  navigator.clipboard.writeText(formData.value.generatedContent).then(() => {
    ElMessage({ type: 'success', message: 'Message copied to clipboard' })
  }).catch(err => {
    console.log(err)
    ElMessage({ type: 'error', message: 'Failed to copy text' })
  })
}

const save = async () => {
  const res = await createContentCenterUser(formData.value)
  if (res.code === 0) {
    ElMessage({
      type: 'success',
      message: 'success'
    })
    setTimeout(function () {
      router.push({ name: 'contentCenter', replace: true })
    }, 1500)
  }
}

const cancel = (val) => {
  if (val == 0) {
    resetFormData()
  }
  step.value = val
}

</script>

<style scoped>
.tooltip-width-400 {
  width: 400px !important;
}

.el-collapse-item__header {
  border: none !important;
}
</style>
