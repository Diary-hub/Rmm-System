<script setup lang="ts">
import { Search, Bell, UserCircle, ChevronRight, Home } from 'lucide-vue-next'
import { useRoute } from 'vue-router'

const route = useRoute()
</script>

<template>
    <header
        class="h-16 bg-white dark:bg-slate-950 border-b border-slate-200 dark:border-slate-800 flex items-center justify-between px-6 sticky top-0 z-10">

        <div class="flex items-center text-sm text-slate-500 dark:text-slate-400">
            <Home class="w-4 h-4 mr-2" />
            <span>My Organization</span>
            <ChevronRight class="w-4 h-4 mx-1" />
            <span class="font-medium text-slate-900 dark:text-slate-100">{{ route.name }}</span>
        </div>

        <div class="flex items-center space-x-4">
            <div class="relative">
                <Search class="w-4 h-4 absolute left-3 top-1/2 transform -translate-y-1/2 text-slate-400" />
                <input type="text" placeholder="Search endpoints..."
                    class="pl-9 pr-4 py-1.5 text-sm bg-slate-100 dark:bg-slate-900 border-transparent rounded-md focus:border-blue-500 focus:ring-1 focus:ring-blue-500 outline-none w-64" />
            </div>

            <button class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-300">
                <Bell class="w-5 h-5" />
            </button>

            <div class="flex items-center space-x-2 border-l border-slate-200 dark:border-slate-800 pl-4">
                <UserCircle class="w-6 h-6 text-slate-400" />
                <span class="text-sm font-medium text-slate-700 dark:text-slate-300">Admin</span>
            </div>
        </div>
    </header>
</template>