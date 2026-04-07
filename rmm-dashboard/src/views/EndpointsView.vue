<script setup lang="ts">
import { ref, computed, onMounted, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { getLiveEndpoints, getScripts, executeBulkScript, sendCommand } from '../lib/api' // NEW: Import our live API call
import type { Endpoint } from '../types'

// UI Components
import { Input } from '../components/ui/input'
import { Button } from '../components/ui/button'
import { Badge } from '../components/ui/badge'
import { Checkbox } from '../components/ui/checkbox'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../components/ui/table'
import {
    DropdownMenu, DropdownMenuContent, DropdownMenuItem,
    DropdownMenuTrigger
} from '../components/ui/dropdown-menu'
import {
    Sheet, SheetContent, SheetTitle, SheetDescription,
} from '../components/ui/sheet'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../components/ui/tabs'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription, DialogFooter } from '../components/ui/dialog'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../components/ui/select'
import { ScrollArea } from '../components/ui/scroll-area'
// Icons
import { Search, Filter, Plus, MoreHorizontal, Terminal, Power, ShieldAlert, Cpu, HardDrive, Network, Monitor, Code } from 'lucide-vue-next'

// CHANGED: endpoints starts as an empty array now
const endpoints = ref<Endpoint[]>([])
const router = useRouter()
const isLoading = ref(true)
const searchQuery = ref('')
const selected = ref<string[]>([])
// Details Panel State
const isDetailsOpen = ref(false)
const activeEndpoint = ref<Endpoint | null>(null)


// --- Script Execution State ---
const scripts = ref<any[]>([]) // Using any[] here to save time, ideally import the Script type
const isScriptModalOpen = ref(false)
const selectedScriptId = ref<string>('')
const isExecuting = ref(false)

const openScriptModal = async () => {
    if (scripts.value.length === 0) {
        scripts.value = await getScripts()
    }
    selectedScriptId.value = ''
    isScriptModalOpen.value = true
}

const runBulkScript = async () => {
    if (!selectedScriptId.value || selected.value.length === 0) return

    isExecuting.value = true
    try {
        const targetIds = [...selected.value]
        const result = await executeBulkScript(parseInt(selectedScriptId.value), targetIds)
        // In a real app, we'd use a Toast notification here. For now, we log it.
        console.log(`Success! Dispatched to ${result.dispatched_to} devices.`)

        isScriptModalOpen.value = false
        selected.value = [] // Uncheck the boxes after running
    } catch (error) {
        console.error("Failed to execute bulk script", error)
    } finally {
        isExecuting.value = false
    }
}

// Reactive Search Filter
const filteredEndpoints = computed(() => {
    if (!searchQuery.value) return endpoints.value
    const query = searchQuery.value.toLowerCase()
    return endpoints.value.filter(ep =>
        ep.name.toLowerCase().includes(query) ||
        ep.hardware.ipAddress.includes(query) ||
        ep.user.toLowerCase().includes(query)
    )
})

// NEW: Function to fetch data when the page loads
const fetchEndpoints = async () => {
    try {
        isLoading.value = true
        endpoints.value = await getLiveEndpoints()
    } catch (error) {
        console.error("Failed to fetch live endpoints:", error)
    } finally {
        isLoading.value = false
    }
}
// Fetch the data as soon as the component mounts
onMounted(() => {
    fetchEndpoints()
})

// Bulk Selection Logic
const isAllSelected = computed(() => {
    return filteredEndpoints.value.length > 0 && selected.value.length === filteredEndpoints.value.length
})

const toggleAll = (isChecked: boolean) => {
    if (isChecked) {
        // Copy all current IDs into a new array
        selected.value = filteredEndpoints.value.map(ep => ep.id)
    } else {
        // Wipe the array entirely
        selected.value = []
    }
}
const toggleSelection = (id: string, isChecked: boolean) => {
    console.log("ss");

    if (isChecked) {
        // Create a brand new array with the new ID added
        selected.value = [...selected.value, id]
    } else {
        // Create a brand new array with the ID removed
        selected.value = selected.value.filter(itemId => itemId !== id)
    }
}

// Open Details Panel
const openDetails = (ep: Endpoint) => {
    activeEndpoint.value = ep
    isDetailsOpen.value = true
}


// --- Terminal State ---
const isTerminalOpen = ref(false)
const terminalInput = ref('')
const terminalOutput = ref<string[]>([])
const isExecutingCmd = ref(false)

const openTerminal = (ep: Endpoint) => {
    activeEndpoint.value = ep // Share the active endpoint with the Details Sheet
    terminalOutput.value = [`Connected to ${ep.name} (${ep.hardware.ipAddress})`, 'Type a command and press Enter...']
    isTerminalOpen.value = true
}

const executeCommand = async () => {
    if (!terminalInput.value.trim() || !activeEndpoint.value || isExecutingCmd.value) return

    const cmd = terminalInput.value
    terminalOutput.value.push(`> ${cmd}`)
    terminalInput.value = ''
    isExecutingCmd.value = true

    try {
        // Parse the string ID back to a number for the Go Backend
        const res = await sendCommand(parseInt(activeEndpoint.value.id), cmd)
        terminalOutput.value.push(res.output)
    } catch (error: any) {
        terminalOutput.value.push(`Error: ${error.response?.data?.error || 'Execution failed'}`)
    } finally {
        isExecutingCmd.value = false
        scrollToBottom()
    }
}

const scrollToBottom = () => {
    nextTick(() => {
        // Shadcn's scroll area uses this specific attribute
        const scrollable = document.querySelector('[data-radix-scroll-area-viewport]')
        if (scrollable) scrollable.scrollTop = scrollable.scrollHeight
    })
}

</script>

<template>
    <div class="h-full">
        <div class="space-y-4 h-full flex flex-col relative">
        <div class="flex justify-between items-center">
            <div>
                <h2 class="text-2xl font-bold tracking-tight text-slate-900 dark:text-white">Endpoints</h2>
                <p class="text-sm text-slate-500 dark:text-slate-400">Manage, monitor, and connect to your deployed
                    devices.</p>
            </div>
            <Button class="bg-blue-600 hover:bg-blue-700">
                <Plus class="w-4 h-4 mr-2" /> Add Endpoints
            </Button>
        </div>

        <div
            class="flex justify-between items-center bg-white dark:bg-slate-950 p-3 border border-slate-200 dark:border-slate-800 rounded-lg shadow-sm">
            <div class="flex items-center space-x-2">
                <div class="relative w-72">
                    <Search class="w-4 h-4 absolute left-3 top-1/2 transform -translate-y-1/2 text-slate-400" />
                    <Input v-model="searchQuery" placeholder="Search by name, IP, or user..."
                        class="pl-9 h-9 border-slate-200 dark:border-slate-800" />
                </div>
                <Button variant="outline" size="sm" class="h-9">
                    <Filter class="w-4 h-4 mr-2 text-slate-500" /> Filters
                </Button>
            </div>

            <div v-if="selected.length > 0"
                class="flex items-center space-x-2 animate-in fade-in slide-in-from-right-4 duration-200">
                <span class="text-sm font-medium text-slate-600 dark:text-slate-300 mr-2">
                    {{ selected.length }} selected
                </span>

                <Button variant="outline" size="sm" class="h-9 text-blue-600 hover:text-blue-700 hover:bg-blue-50"
                    @click="openScriptModal">
                    <Code class="w-4 h-4 mr-2" /> Run Script
                </Button>

                <Button variant="outline" size="sm"
                    class="h-9 text-orange-600 hover:text-orange-700 hover:bg-orange-50">
                    <Power class="w-4 h-4 mr-2" /> Reboot
                </Button>
            </div>
        </div>

        <div
            class="bg-white dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg shadow-sm flex-1 overflow-hidden">
            <Table>
                <TableHeader class="bg-slate-50 dark:bg-slate-900/50">
                    <TableRow>
                        <TableHead class="w-12 pl-4">
                            <Checkbox :checked="isAllSelected"
                                @update:checked="(checked: boolean) => toggleAll(checked)" />
                        </TableHead>
                        <TableHead>Hostname</TableHead>
                        <TableHead>Status</TableHead>
                        <TableHead>Logged In User</TableHead>
                        <TableHead>OS</TableHead>
                        <TableHead>Alerts</TableHead>
                        <TableHead class="text-right pr-4">Actions</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    <TableRow v-if="isLoading">
                        <TableCell colspan="7" class="h-32 text-center text-slate-500">
                            <div class="flex flex-col items-center justify-center space-y-2">
                                <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
                                <p>Syncing endpoints with backend...</p>
                            </div>
                        </TableCell>
                    </TableRow>
                    <TableRow v-for="ep in filteredEndpoints" :key="ep.id"
                        class="hover:bg-slate-50 dark:hover:bg-slate-900/50 cursor-pointer" @click="openDetails(ep)">
                        <TableCell class="pl-4" @click.stop>
                            <Checkbox :model-value="selected.includes(ep.id)"
                                @update:modelValue="(checked: any) => { console.log('changed', checked); toggleSelection(ep.id, !!checked) }" />
                        </TableCell>

                        <TableCell>
                            <div class="font-medium text-blue-600 dark:text-blue-400 hover:underline">{{ ep.name }}
                            </div>
                            <div class="text-xs text-slate-500 font-mono mt-0.5">{{ ep.hardware.ipAddress }}</div>
                        </TableCell>

                        <TableCell>
                            <Badge :variant="ep.status === 'Connected' ? 'default' : 'destructive'" class="shadow-none"
                                :class="ep.status === 'Connected' ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400' : ''">
                                {{ ep.status }}
                            </Badge>
                        </TableCell>

                        <TableCell class="text-sm text-slate-600 dark:text-slate-300">{{ ep.user }}</TableCell>

                        <TableCell>
                            <div class="text-sm text-slate-900 dark:text-slate-100">{{ ep.os }}</div>
                            <div class="text-xs text-slate-500 mt-0.5">{{ ep.architecture }}</div>
                        </TableCell>

                        <TableCell>
                            <div class="flex space-x-2">
                                <Badge v-if="ep.vulnerabilities.critical > 0" variant="destructive"
                                    class="shadow-none flex items-center bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400">
                                    <ShieldAlert class="w-3 h-3 mr-1" /> {{ ep.vulnerabilities.critical }}
                                </Badge>
                            </div>
                        </TableCell>

                        <TableCell class="text-right pr-4" @click.stop>
                            <div class="flex items-center justify-end space-x-2">
                                <Button 
                                    v-if="ep.os?.toLowerCase().includes('windows')"
                                    variant="outline" 
                                    size="sm" 
                                    class="h-8 px-2 text-blue-600 border-blue-200 hover:bg-blue-50"
                                    @click.stop="router.push(`/remote-control/${ep.id}`)"
                                >
                                    <Monitor class="w-4 h-4 mr-1.5" /> Connect
                                </Button>
                                <DropdownMenu>
                                    <DropdownMenuTrigger as-child>
                                        <Button variant="ghost" class="h-8 w-8 p-0">
                                            <MoreHorizontal class="h-4 w-4" />
                                        </Button>
                                    </DropdownMenuTrigger>
                                    <DropdownMenuContent align="end">
                                        <DropdownMenuItem
                                            class="cursor-pointer font-medium text-emerald-600 dark:text-emerald-400"
                                            @click="openTerminal(ep)">
                                            <Terminal class="mr-2 h-4 w-4" /> Connect Terminal
                                        </DropdownMenuItem>
                                        <DropdownMenuItem class="cursor-pointer">
                                            <Power class="mr-2 h-4 w-4" /> Reboot Device
                                        </DropdownMenuItem>
                                    </DropdownMenuContent>
                                </DropdownMenu>
                            </div>
                        </TableCell>
                    </TableRow>
                </TableBody>
            </Table>
        </div>

        <Sheet v-model:open="isDetailsOpen">
            <SheetContent
                class="w-[400px] sm:w-[540px] sm:max-w-none overflow-y-auto bg-slate-50 dark:bg-slate-950 p-0 border-l border-slate-200 dark:border-slate-800">

                <div v-if="activeEndpoint" class="h-full flex flex-col">
                    <div class="p-6 bg-white dark:bg-slate-900 border-b border-slate-200 dark:border-slate-800">
                        <div class="flex justify-between items-start mb-2">
                            <div>
                                <SheetTitle class="text-2xl font-bold text-slate-900 dark:text-white">{{
                                    activeEndpoint.name }}</SheetTitle>
                                <SheetDescription class="font-mono text-sm mt-1">{{ activeEndpoint.hardware.ipAddress }}
                                    • {{ activeEndpoint.hardware.mac }}</SheetDescription>
                            </div>
                            <Badge :variant="activeEndpoint.status === 'Connected' ? 'default' : 'destructive'"
                                :class="activeEndpoint.status === 'Connected' ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400' : ''">
                                {{ activeEndpoint.status }}
                            </Badge>
                        </div>

                        <div class="flex space-x-2 mt-4">
                            <Button size="sm" class="bg-blue-600 hover:bg-blue-700"
                                @click="openTerminal(activeEndpoint)">
                                <Terminal class="w-4 h-4 mr-2" /> Remote Shell
                            </Button>
                            <Button 
                                v-if="activeEndpoint.os?.toLowerCase().includes('windows')"
                                size="sm" 
                                variant="outline" 
                                class="border-blue-600 text-blue-600 hover:bg-blue-50"
                                @click="router.push(`/remote-control/${activeEndpoint.id}`)"
                            >
                                <Monitor class="w-4 h-4 mr-2" /> RDP Session
                            </Button>
                            <Button size="sm" variant="outline">
                                <Power class="w-4 h-4 mr-2" /> Reboot
                            </Button>
                        </div>
                    </div>

                    <div class="flex-1 p-6">
                        <Tabs defaultValue="hardware" class="w-full">
                            <TabsList class="grid w-full grid-cols-3 mb-6 bg-slate-200/50 dark:bg-slate-800/50">
                                <TabsTrigger value="hardware">Hardware</TabsTrigger>
                                <TabsTrigger value="software">Software & OS</TabsTrigger>
                                <TabsTrigger value="alerts">Alerts <span
                                        v-if="activeEndpoint.vulnerabilities.critical > 0"
                                        class="ml-1.5 w-2 h-2 rounded-full bg-red-500"></span></TabsTrigger>
                            </TabsList>

                            <TabsContent value="hardware" class="space-y-6">

                                <div class="space-y-3">
                                    <div class="flex items-center text-slate-900 dark:text-white font-semibold">
                                        <Cpu class="w-5 h-5 mr-2 text-slate-500" /> Processor
                                    </div>
                                    <div
                                        class="grid grid-cols-3 text-sm border border-slate-200 dark:border-slate-800 rounded-lg overflow-hidden bg-white dark:bg-slate-900">
                                        <div
                                            class="p-3 bg-slate-50 dark:bg-slate-800/50 text-slate-500 font-medium border-r border-b border-slate-200 dark:border-slate-800">
                                            Model</div>
                                        <div
                                            class="p-3 col-span-2 border-b border-slate-200 dark:border-slate-800 text-slate-900 dark:text-slate-200">
                                            {{ activeEndpoint.hardware.cpuName }}</div>
                                        <div
                                            class="p-3 bg-slate-50 dark:bg-slate-800/50 text-slate-500 font-medium border-r border-slate-200 dark:border-slate-800">
                                            Cores</div>
                                        <div class="p-3 col-span-2 text-slate-900 dark:text-slate-200">{{
                                            activeEndpoint.hardware.cpuSize }}</div>
                                    </div>
                                </div>

                                <div class="grid grid-cols-2 gap-4">
                                    <div
                                        class="border border-slate-200 dark:border-slate-800 p-4 rounded-lg bg-white dark:bg-slate-900">
                                        <div class="flex items-center text-slate-500 mb-2 font-medium text-sm">
                                            <Monitor class="w-4 h-4 mr-2" /> Memory (RAM)
                                        </div>
                                        <div class="text-xl font-bold text-slate-900 dark:text-white">{{
                                            activeEndpoint.hardware.ram }}</div>
                                    </div>

                                    <div
                                        class="border border-slate-200 dark:border-slate-800 p-4 rounded-lg bg-white dark:bg-slate-900">
                                        <div class="flex items-center text-slate-500 mb-2 font-medium text-sm">
                                            <HardDrive class="w-4 h-4 mr-2" /> System Disk
                                        </div>
                                        <div class="text-xl font-bold text-slate-900 dark:text-white">{{
                                            activeEndpoint.hardware.disk }}</div>
                                    </div>
                                </div>

                                <div class="space-y-3">
                                    <div class="flex items-center text-slate-900 dark:text-white font-semibold">
                                        <Network class="w-5 h-5 mr-2 text-slate-500" /> Network Interface
                                    </div>
                                    <div
                                        class="grid grid-cols-3 text-sm border border-slate-200 dark:border-slate-800 rounded-lg overflow-hidden bg-white dark:bg-slate-900">
                                        <div
                                            class="p-3 bg-slate-50 dark:bg-slate-800/50 text-slate-500 font-medium border-r border-b border-slate-200 dark:border-slate-800">
                                            Adapter</div>
                                        <div
                                            class="p-3 col-span-2 border-b border-slate-200 dark:border-slate-800 text-slate-900 dark:text-slate-200">
                                            {{ activeEndpoint.hardware.nic }}</div>
                                        <div
                                            class="p-3 bg-slate-50 dark:bg-slate-800/50 text-slate-500 font-medium border-r border-slate-200 dark:border-slate-800">
                                            MAC Address</div>
                                        <div class="p-3 col-span-2 text-slate-900 dark:text-slate-200 font-mono">{{
                                            activeEndpoint.hardware.mac }}</div>
                                    </div>
                                </div>

                            </TabsContent>

                            <TabsContent value="software" class="space-y-4">
                                <div
                                    class="grid grid-cols-3 text-sm border border-slate-200 dark:border-slate-800 rounded-lg overflow-hidden bg-white dark:bg-slate-900">
                                    <div
                                        class="p-3 bg-slate-50 dark:bg-slate-800/50 text-slate-500 font-medium border-r border-b border-slate-200 dark:border-slate-800">
                                        Operating System</div>
                                    <div
                                        class="p-3 col-span-2 border-b border-slate-200 dark:border-slate-800 text-slate-900 dark:text-slate-200">
                                        {{ activeEndpoint.os }}</div>

                                    <div
                                        class="p-3 bg-slate-50 dark:bg-slate-800/50 text-slate-500 font-medium border-r border-b border-slate-200 dark:border-slate-800">
                                        Platform</div>
                                    <div
                                        class="p-3 col-span-2 border-b border-slate-200 dark:border-slate-800 text-slate-900 dark:text-slate-200">
                                        {{ activeEndpoint.platform }} ({{ activeEndpoint.architecture }})</div>

                                    <div
                                        class="p-3 bg-slate-50 dark:bg-slate-800/50 text-slate-500 font-medium border-r border-b border-slate-200 dark:border-slate-800">
                                        Agent Version</div>
                                    <div
                                        class="p-3 col-span-2 border-b border-slate-200 dark:border-slate-800 text-slate-900 dark:text-slate-200 font-mono">
                                        {{ activeEndpoint.agentVersion }}</div>

                                    <div
                                        class="p-3 bg-slate-50 dark:bg-slate-800/50 text-slate-500 font-medium border-r border-slate-200 dark:border-slate-800">
                                        Last Boot</div>
                                    <div class="p-3 col-span-2 text-slate-900 dark:text-slate-200">{{
                                        activeEndpoint.lastBootTime }}</div>
                                </div>
                            </TabsContent>

                            <TabsContent value="alerts" class="space-y-4">
                                <div
                                    class="border border-red-200 dark:border-red-900/50 p-4 rounded-lg bg-red-50 dark:bg-red-900/10">
                                    <div
                                        class="flex items-center text-red-800 dark:text-red-400 mb-2 font-bold text-sm">
                                        <ShieldAlert class="w-5 h-5 mr-2" /> Critical Vulnerabilities
                                    </div>
                                    <div class="text-3xl font-bold text-red-600 dark:text-red-500">{{
                                        activeEndpoint.vulnerabilities.critical }}</div>
                                    <p class="text-sm text-red-600/80 dark:text-red-400 mt-1">Requires immediate
                                        patching.</p>
                                </div>
                            </TabsContent>
                        </Tabs>
                    </div>
                </div>
            </SheetContent>
        </Sheet>
    </div>

    <Dialog v-model:open="isScriptModalOpen">
        <DialogContent class="sm:max-w-[500px] bg-white dark:bg-slate-950">
            <DialogHeader>
                <DialogTitle>Execute Automation Script</DialogTitle>
                <DialogDescription>
                    This script will be executed instantly on the {{ selected.length }} selected endpoint(s).
                </DialogDescription>
            </DialogHeader>

            <div class="py-4 space-y-4">
                <div class="space-y-2">
                    <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Select Script</label>
                    <Select v-model="selectedScriptId">
                        <SelectTrigger>
                            <SelectValue placeholder="Choose a script from the library..." />
                        </SelectTrigger>
                        <SelectContent>
                            <SelectItem v-for="script in scripts" :key="script.ID" :value="script.ID.toString()">
                                <div class="flex flex-col">
                                    <span class="font-medium">{{ script.Name }}</span>
                                    <span class="text-xs text-slate-500">{{ script.Description }}</span>
                                </div>
                            </SelectItem>
                        </SelectContent>
                    </Select>
                </div>

                <div
                    class="bg-amber-50 dark:bg-amber-900/10 border border-amber-200 dark:border-amber-900/50 p-3 rounded-md flex items-start space-x-3">
                    <ShieldAlert class="w-5 h-5 text-amber-600 mt-0.5" />
                    <div class="text-sm text-amber-800 dark:text-amber-400">
                        <strong>Warning:</strong> Scripts are executed with SYSTEM/root privileges. This action cannot
                        be undone.
                    </div>
                </div>
            </div>

            <DialogFooter>
                <Button variant="outline" @click="isScriptModalOpen = false" :disabled="isExecuting">Cancel</Button>
                <Button class="bg-blue-600 hover:bg-blue-700 text-white" @click="runBulkScript"
                    :disabled="!selectedScriptId || isExecuting">
                    {{ isExecuting ? 'Dispatching...' : 'Execute Now' }}
                </Button>
            </DialogFooter>
        </DialogContent>
    </Dialog>
    <Dialog v-model:open="isTerminalOpen">
        <DialogContent class="sm:max-w-[700px] bg-slate-950 border-slate-800 text-slate-100 z-[60]">
            <DialogHeader>
                <DialogTitle class="text-slate-200">Remote Terminal: {{ activeEndpoint?.name }}</DialogTitle>
                <DialogDescription class="text-slate-500">Executing commands as SYSTEM/root.</DialogDescription>
            </DialogHeader>

            <div class="flex flex-col gap-4">
                <ScrollArea
                    class="h-[400px] w-full rounded-md border border-slate-800 bg-black p-4 font-mono text-sm shadow-inner"
                    ref="outputScrollRef">
                    <div v-for="(line, index) in terminalOutput" :key="index" class="whitespace-pre-wrap mb-1"
                        :class="line.startsWith('>') ? 'text-emerald-400 font-bold' : 'text-slate-300'">
                        {{ line }}
                    </div>
                </ScrollArea>

                <div class="flex items-center space-x-2">
                    <span class="text-emerald-500 font-mono font-bold">$</span>
                    <Input v-model="terminalInput" @keyup.enter="executeCommand" :disabled="isExecutingCmd"
                        placeholder="Enter shell command..."
                        class="flex-1 bg-slate-900 border-slate-700 text-white font-mono focus-visible:ring-emerald-500" />
                    <Button @click="executeCommand" :disabled="isExecutingCmd"
                        class="bg-emerald-600 hover:bg-emerald-700">
                        {{ isExecutingCmd ? 'Running...' : 'Send' }}
                    </Button>
                </div>
            </div>
        </DialogContent>
    </Dialog>
    </div>
</template>