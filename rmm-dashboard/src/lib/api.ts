import axios from 'axios';
import type { Endpoint } from '@/types'

export const apiClient = axios.create({
    baseURL: 'http://localhost:8080/api/v1',
    headers: {
        'Content-Type': 'application/json',
    },
});

export const sendCommand = async (deviceId: number, command: string) => {
    const response = await apiClient.post(`/devices/${deviceId}/command`, { command });
    return response.data;
};

export interface Device {
    ID: number;
    Hostname: string;
    OSType: string;
    IPAddress: string;
    Status: string;
    LastSeenAt: string;
}

export interface Script {
    ID: number;
    Name: string;
    Description: string;
    Language: string;
}

export const getScripts = async (): Promise<Script[]> => {
    const response = await apiClient.get<Script[]>('/scripts');
    return response.data;
};

export const executeBulkScript = async (scriptId: number, deviceIds: string[]) => {
    // Convert string IDs back to numbers for the Go Backend
    const numericIds = deviceIds.map(id => parseInt(id, 10));
    const response = await apiClient.post('/scripts/bulk-execute', {
        script_id: scriptId,
        device_ids: numericIds
    });
    return response.data;
};


export const getLiveEndpoints = async (): Promise<Endpoint[]> => {
    const response = await apiClient.get<any[]>('/devices');

    return response.data.map((device: any): Endpoint => {
        // Format the dates to look clean in the UI
        const bootDate = new Date(device.LastBootTime);
        const seenDate = new Date(device.LastSeenAt);

        return {
            id: device.ID.toString(),
            name: device.Hostname,
            comment: 'Registered via Agent',
            user: 'SYSTEM', // We will pull the actual logged-in user in a later phase
            status: device.Status === 'online' ? 'Connected' : 'Disconnected',
            reboot: 'Not required',
            os: `${device.OSType} ${device.OSVersion || ''}`.trim(),
            platform: device.Platform || 'Unknown',
            architecture: device.Architecture || 'Unknown',
            agentVersion: device.AgentVer || '1.0.0',
            lastSeen: seenDate.toLocaleString(),
            lastBootTime: bootDate.toLocaleString(),

            // We haven't built the vulnerability scanner yet, so we default to 0 for now
            vulnerabilities: { critical: 0, nonCritical: 0 },
            missingUpdates: { critical: 0, nonCritical: 0 },

            hardware: {
                manufacturer: 'Standard PC', // Can be fetched via WMI later
                cpuName: device.CPUName || 'Unknown CPU',
                cpuSize: device.CPUCores || 'Unknown Cores',
                gpuModel: 'Standard Graphics',
                ram: device.RAM || 'Unknown',
                disk: device.Disk || 'Unknown',
                nic: 'Primary Adapter',
                mac: device.MACAddress || 'Unknown',
                ipAddress: device.IPAddress || 'Unknown',
                serialNumber: device.UUID,
            }
        };
    });
};