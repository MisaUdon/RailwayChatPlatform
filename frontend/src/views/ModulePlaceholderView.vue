<script setup lang="ts">
defineProps<{ title: string; description: string }>()
</script>

<template>
  <section class="placeholder-panel">
    <el-tag>模块占位页</el-tag>
    <h1>{{ title }}</h1>
    <p>{{ description }}</p>
    <RouterLink to="/" custom v-slot="{ navigate }">
      <el-button @click="navigate">返回首页</el-button>
    </RouterLink>
  </section>
</template>
