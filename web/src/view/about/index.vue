<template>
  <div>
    <el-row :gutter="10">
      <el-col :span="24">
        <el-card>
          <template #header>
            <el-divider>Pro Searcher</el-divider>
          </template>
          <div>
            <!-- <el-text class="mx-0"
                     size="large">
            </el-text> -->
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>

defineOptions({
  name: 'About'
})
</script>

<style scoped>
.load-more {
  margin-left: 120px;
}

.avatar-img {
  float: left;
  height: 40px;
  width: 40px;
  border-radius: 50%;
  -webkit-border-radius: 50%;
  -moz-border-radius: 50%;
  margin-top: 15px;
}

.org-img {
  height: 150px;
  width: 150px;
}

.author-name {
  float: left;
  line-height: 65px !important;
  margin-left: 10px;
  color: darkblue;
  line-height: 100px;
  font-family: "Lucida Sans", "Lucida Sans Regular", "Lucida Grande",
    "Lucida Sans Unicode", Geneva, Verdana, sans-serif;
}

.dom-center {
  margin-left: 50%;
  transform: translateX(-50%);
}

.el-text p{
  font-size: medium;
  padding-top: 5px;
  padding-bottom: 5px;
  line-height: 25px;
}
</style>
