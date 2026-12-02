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

<style scoped>
.app-shell {
  display: flex;
  flex-direction: column;
  height: 100vh;
  overflow: hidden;
  background:
    radial-gradient(ellipse 58% 64% at 30% 48%, var(--halo-green), transparent 62%),
    radial-gradient(ellipse 50% 60% at 78% 30%, var(--halo-amber), transparent 60%),
    var(--bg);
}
.app-body {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(0, 1fr) 332px;
  grid-template-rows: minmax(0, 1fr);
  overflow: hidden;
}
.app-side {
  display: flex;
  flex-direction: column;
  min-height: 0;
  border-left: 1px solid var(--line);
  background: color-mix(in srgb, var(--panel) 55%, transparent);
}
/* 提示做成浮层：出现时不挤占布局，星图高度不跟着变 */
.app-foot {
  position: fixed;
  left: 50%;
  bottom: 18px;
  transform: translateX(-50%);
  z-index: 50;
  display: flex;
  align-items: center;
  gap: 12px;
  max-width: calc(100vw - 32px);
  padding: 9px 14px;
  border: 1px solid var(--line-strong);
  border-radius: 10px;
  background: var(--panel);
  box-shadow: 0 10px 30px rgba(10, 14, 20, .18);
  font-size: 12px;
  color: var(--muted);
}
.app-foot[hidden] { display: none; }
.app-foot .error { color: var(--warn); white-space: pre-wrap; }
.app-foot .notice { white-space: pre-wrap; }
.app-foot .notice.ok { color: var(--up); }
.app-foot .notice.bad { color: var(--down); }

@media (max-width: 820px) {
  .app-shell { height: auto; min-height: 100vh; overflow: visible; }
  .app-body { display: block; }
  .app-side { border-left: 0; border-top: 1px solid var(--line); }
  .app-foot { padding: 10px 16px; }
}
</style>
