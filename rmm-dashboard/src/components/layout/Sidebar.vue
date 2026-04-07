<script setup lang="ts">
import {
    LayoutDashboard,
    MonitorSmartphone,
    ShieldAlert,
    Package,
    History,
    FileBarChart,
    Settings
} from 'lucide-vue-next'
</script>

<template>
    <aside
        class="w-64 border-r border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-950 flex flex-col h-screen fixed left-0 top-0">
        <div class="h-16 flex items-center px-6 border-b border-slate-200 dark:border-slate-800">
            <h1 class="text-2xl font-bold text-blue-600 dark:text-blue-500 italic tracking-tighter">ActionRMM</h1>
        </div>

        <nav class="flex-1 overflow-y-auto py-4 px-3 space-y-1">
            <router-link to="/" class="nav-item" active-class="nav-active">
                <LayoutDashboard class="w-5 h-5 mr-3" /> Dashboard
            </router-link>

            <p class="px-3 pt-4 pb-2 text-xs font-semibold text-slate-400 uppercase tracking-wider">Management</p>

            <router-link to="/endpoints" class="nav-item" active-class="nav-active">
                <MonitorSmartphone class="w-5 h-5 mr-3" /> Endpoints
            </router-link>
            <a href="#" class="nav-item">
                <ShieldAlert class="w-5 h-5 mr-3" /> Vulnerabilities
            </a>
            <a href="#" class="nav-item">
                <Package class="w-5 h-5 mr-3" /> Installed Software
            </a>
            <a href="#" class="nav-item">
                <History class="w-5 h-5 mr-3" /> Update Approval
            </a>

            <p class="px-3 pt-4 pb-2 text-xs font-semibold text-slate-400 uppercase tracking-wider">Reports & Alerts</p>
            <a href="#" class="nav-item">
                <FileBarChart class="w-5 h-5 mr-3" /> Custom Reports
            </a>
            <a href="#" class="nav-item">
                <Settings class="w-5 h-5 mr-3" /> Configuration
            </a>
        </nav>
    </aside>
</template>

<style scoped>
.nav-item {
    @apply flex items-center px-3 py-2 text-sm font-medium rounded-md text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-900 transition-colors;
}

.nav-active {
    @apply bg-blue-50 text-blue-700 dark:bg-blue-900/20 dark:text-blue-400;
}
</style>