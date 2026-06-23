<!--
 * @Author: fukaidong
 * @Description: -
 * @Date: 2026-05-15
 * @LastEditTime: 2026-05-19
-->
<script setup lang="ts">
import { RouterView } from 'vue-router'
import { NMessageProvider, NDialogProvider, NNotificationProvider, NLoadingBarProvider } from 'naive-ui'
</script>

<template>
  <NLoadingBarProvider>
    <NDialogProvider>
      <NNotificationProvider>
        <NMessageProvider>
          <RouterView />
        </NMessageProvider>
      </NNotificationProvider>
    </NDialogProvider>
  </NLoadingBarProvider>
</template>

<style>
html, body, #app {
  width: 100%;
  height: 100%;
}
</style>
