<script setup lang="ts">
import { mockDashboardStats } from '@/mock/data'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Progress } from '@/components/ui/progress'
import {
    Server,
    LayoutGrid,
    Bug,
    Download,
    Activity
} from 'lucide-vue-next'

const stats = mockDashboardStats

// Helper to calculate percentages for the progress bars
const calcPercent = (value: number, total: number) => (value / total) * 100
</script>

<template>
    <div class="space-y-6">
        <div>
            <h2 class="text-2xl font-bold tracking-tight text-slate-900 dark:text-white">Dashboard</h2>
            <p class="text-sm text-slate-500 dark:text-slate-400">Overview of your entire IT infrastructure.</p>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">

            <Card class="border-slate-200 dark:border-slate-800 shadow-sm">
                <CardHeader class="pb-2">
                    <CardTitle class="text-lg font-semibold text-slate-800 dark:text-slate-200">Overview</CardTitle>
                </CardHeader>
                <CardContent>
                    <div class="grid grid-cols-2 gap-6 mt-4">
                        <div class="flex items-center space-x-4">
                            <div class="p-3 bg-blue-50 dark:bg-blue-900/20 rounded-lg text-blue-600 dark:text-blue-400">
                                <Server class="w-6 h-6" />
                            </div>
                            <div>
                                <p class="text-2xl font-bold">{{ stats.totalEndpoints.toLocaleString() }}</p>
                                <p class="text-sm text-slate-500">Endpoints</p>
                            </div>
                        </div>

                        <div class="flex items-center space-x-4">
                            <div
                                class="p-3 bg-indigo-50 dark:bg-indigo-900/20 rounded-lg text-indigo-600 dark:text-indigo-400">
                                <LayoutGrid class="w-6 h-6" />
                            </div>
                            <div>
                                <p class="text-2xl font-bold">{{ stats.installedApps.toLocaleString() }}</p>
                                <p class="text-sm text-slate-500">Installed apps</p>
                            </div>
                        </div>

                        <div class="flex items-center space-x-4">
                            <div class="p-3 bg-red-50 dark:bg-red-900/20 rounded-lg text-red-600 dark:text-red-400">
                                <Bug class="w-6 h-6" />
                            </div>
                            <div>
                                <p class="text-2xl font-bold">{{ stats.totalVulnerabilities.toLocaleString() }}</p>
                                <p class="text-sm text-slate-500">Vulnerabilities</p>
                            </div>
                        </div>

                        <div class="flex items-center space-x-4">
                            <div
                                class="p-3 bg-amber-50 dark:bg-amber-900/20 rounded-lg text-amber-600 dark:text-amber-400">
                                <Download class="w-6 h-6" />
                            </div>
                            <div>
                                <p class="text-2xl font-bold">{{ stats.missingUpdates.toLocaleString() }}</p>
                                <p class="text-sm text-slate-500">Missing updates</p>
                            </div>
                        </div>
                    </div>
                </CardContent>
            </Card>

            <Card class="border-slate-200 dark:border-slate-800 shadow-sm">
                <CardHeader class="pb-2">
                    <CardTitle class="text-lg font-semibold text-slate-800 dark:text-slate-200">Endpoint Summary
                    </CardTitle>
                </CardHeader>
                <CardContent>
                    <div class="grid grid-cols-2 gap-x-8 gap-y-6 mt-4">

                        <div class="space-y-2">
                            <div class="flex justify-between items-end">
                                <p class="text-2xl font-bold">{{ stats.endpointsLast7Days.toLocaleString() }}</p>
                            </div>
                            <Progress :model-value="calcPercent(stats.endpointsLast7Days, stats.totalEndpoints)"
                                class="h-2 bg-slate-100 dark:bg-slate-800 [&>div]:bg-emerald-500" />
                            <p class="text-xs text-slate-500">Last seen within 7 days</p>
                        </div>

                        <div class="space-y-2">
                            <div class="flex justify-between items-end">
                                <p class="text-2xl font-bold">{{ stats.endpointsLast30Days.toLocaleString() }}</p>
                            </div>
                            <Progress :model-value="calcPercent(stats.endpointsLast30Days, stats.totalEndpoints)"
                                class="h-2 bg-slate-100 dark:bg-slate-800 [&>div]:bg-amber-500" />
                            <p class="text-xs text-slate-500">Last seen 8-30 days ago</p>
                        </div>

                        <div class="space-y-2">
                            <div class="flex justify-between items-end">
                                <p class="text-2xl font-bold">{{ stats.endpointsOver30Days.toLocaleString() }}</p>
                            </div>
                            <Progress :model-value="calcPercent(stats.endpointsOver30Days, stats.totalEndpoints)"
                                class="h-2 bg-slate-100 dark:bg-slate-800 [&>div]:bg-red-500" />
                            <p class="text-xs text-slate-500">Last seen 31+ days ago</p>
                        </div>

                        <div class="space-y-2">
                            <div class="flex justify-between items-end">
                                <p class="text-2xl font-bold">{{ stats.rebootRequiredCount.toLocaleString() }}</p>
                            </div>
                            <Progress :model-value="calcPercent(stats.rebootRequiredCount, stats.totalEndpoints)"
                                class="h-2 bg-slate-100 dark:bg-slate-800 [&>div]:bg-orange-500" />
                            <p class="text-xs text-slate-500">Reboot required</p>
                        </div>

                    </div>
                </CardContent>
            </Card>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">

            <Card class="border-slate-200 dark:border-slate-800 shadow-sm">
                <CardHeader class="pb-2">
                    <CardTitle class="text-lg font-semibold text-slate-800 dark:text-slate-200">Vulnerability Compliance
                    </CardTitle>
                </CardHeader>
                <CardContent class="flex items-center space-x-8 mt-4">
                    <div
                        class="relative w-32 h-32 rounded-full border-8 border-red-500 flex items-center justify-center">
                        <div class="text-center">
                            <span class="text-2xl font-bold text-slate-900 dark:text-white">175</span>
                            <p class="text-[10px] text-slate-500 uppercase font-bold tracking-wider">Need Attention</p>
                        </div>
                    </div>

                    <div class="space-y-3 flex-1">
                        <h4
                            class="text-sm font-semibold text-slate-700 dark:text-slate-300 border-b border-slate-100 dark:border-slate-800 pb-2">
                            Service-Level Agreement:</h4>
                        <ul class="text-sm space-y-2 text-slate-600 dark:text-slate-400">
                            <li class="flex justify-between"><span>Critical in 7 day(s)</span></li>
                            <li class="flex justify-between"><span>High in 15 day(s)</span></li>
                            <li class="flex justify-between"><span>Medium in 30 day(s)</span></li>
                            <li class="flex justify-between"><span>Low in 60 day(s)</span></li>
                        </ul>
                    </div>
                </CardContent>
            </Card>

            <Card class="border-slate-200 dark:border-slate-800 shadow-sm">
                <CardHeader class="pb-2">
                    <CardTitle class="text-lg font-semibold text-slate-800 dark:text-slate-200">Vulnerability Deadlines
                    </CardTitle>
                </CardHeader>
                <CardContent class="mt-4">
                    <div
                        class="bg-slate-50 dark:bg-slate-900 rounded-lg p-6 border border-slate-100 dark:border-slate-800 flex items-center justify-center h-40">
                        <div class="text-center">
                            <Activity class="w-8 h-8 text-slate-400 mx-auto mb-2" />
                            <p class="text-sm text-slate-500">Deadline Matrix Generation Active</p>
                        </div>
                    </div>
                </CardContent>
            </Card>

        </div>
    </div>
</template>