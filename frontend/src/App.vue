<script setup lang="ts">
import MessagesSide from './components/MessagesSide.vue'
import SitesPanel from './components/SitesPanel.vue'
import StarPanel from './components/StarPanel.vue'
import TopBar from './components/TopBar.vue'
import { footerVisible, state } from './store'
</script>

<template>
  <div class="app-shell">
    <TopBar />
    <div class="app-body">
      <StarPanel />
      <aside class="app-side">
        <SitesPanel />
        <MessagesSide />
      </aside>
    </div>
    <footer class="app-foot" id="footer" :hidden="!footerVisible">
      <span id="error" class="error" :hidden="!state.error">{{ state.error }}</span>
      <span id="notice" class="notice" :class="state.notice?.tone" :hidden="!state.notice">{{ state.notice?.message }}</span>
    </footer>
  </div>
</template>
