// src/types/index.ts

export type ConnectionStatus = 'Connected' | 'Disconnected' | 'Pending';
export type RebootStatus = 'Required' | 'Not required';

export interface HardwareInfo {
    manufacturer: string;
    cpuName: string;
    cpuSize: string;
    gpuModel: string;
    ram: string;
    disk: string;
    nic: string;
    mac: string;
    ipAddress: string;
    serialNumber: string;
}
export interface Script {
    ID: number;
    Name: string;
    Description: string;
    Language: string;
}

export interface Endpoint {
    id: string;
    name: string;
    comment: string;
    user: string;
    status: ConnectionStatus;
    reboot: RebootStatus;
    os: string;
    platform: 'Windows' | 'Mac' | 'Linux';
    architecture: string;
    agentVersion: string;
    lastSeen: string;
    lastBootTime: string;
    vulnerabilities: {
        critical: number;
        nonCritical: number;
    };
    missingUpdates: {
        critical: number;
        nonCritical: number;
    };
    hardware: HardwareInfo;
}

export interface DashboardOverview {
    totalEndpoints: number;
    installedApps: number;
    totalVulnerabilities: number;
    missingUpdates: number;
    endpointsLast7Days: number;
    endpointsLast30Days: number;
    endpointsOver30Days: number;
    rebootRequiredCount: number;
}