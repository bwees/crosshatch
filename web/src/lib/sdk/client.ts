/**
 * crosshatch
 * (devel)
 * DO NOT MODIFY - This file has been generated using oazapfts.
 * See https://www.npmjs.com/package/oazapfts
 */
import * as Oazapfts from "@oazapfts/runtime";
import * as QS from "@oazapfts/runtime/query";
export const defaults: Oazapfts.Defaults<Oazapfts.CustomHeaders> = {
    headers: {},
    baseUrl: "/"
};
const oazapfts = Oazapfts.runtime(defaults);
export const servers = {};
export type LoginDto = {
    password: string;
    username: string;
};
export type UserDto = {
    id: string;
    isAdmin: boolean;
    username: string;
};
export type Field = {
    /** Name of the JSON field or parameter, such as members[0].userId */
    field: string;
    message: string;
};
export type Problem = {
    /** Stable text for programs */
    code: string;
    /** Text for a person */
    detail?: string;
    /** Wrong fields of the input */
    errors?: Field[];
    requestId: string;
    status: number;
    title: string;
};
export type SetupStatusDto = {
    setupRequired: boolean;
};
export type CreateUserDto = {
    isAdmin?: boolean;
    password: string;
    username: string;
};
export type Filament = {
    brand: string;
    name: string;
    nozzleTempMax: number;
    nozzleTempMin: number;
    trayInfoIdx: string;
    trayType: string;
};
export type NotificationSettingsDto = {
    enabled: boolean;
    notifyComplete: boolean;
    notifyError: boolean;
};
export type UpdateNotificationSettingsDto = {
    enabled: boolean;
    notifyComplete: boolean;
    notifyError: boolean;
};
export type PushSubscriptionDto = {
    auth: string;
    deviceId: string;
    endpoint: string;
    p256dh: string;
};
export type TestNotificationDto = {
    deviceId: string;
    serial: string;
};
export type UnsubscribeDto = {
    deviceId: string;
};
export type VapidDto = {
    publicKey: string;
};
export type Printer = {
    accessCode: string;
    hostIp: string;
    name: string;
    serial: string;
};
export type CreatePrinterDto = {
    accessCode: string;
    hostIp: string;
    name: string;
    serial: string;
};
export type UpdatePrinterDto = {
    accessCode?: string;
    hostIp?: string;
    name?: string;
};
export type StartDryingDto = {
    coolingTemp: number;
    duration: number;
    filament?: string;
    rotateTray?: boolean;
    temperature: number;
};
export type Fan = "part" | "aux" | "chamber";
export type SetFanDto = {
    fan: Fan;
    speed: number;
};
export type SetFilamentDto = {
    amsId: number;
    nozzleTempMax: number;
    nozzleTempMin: number;
    trayColor: string;
    trayId: number;
    trayInfoIdx: string;
    trayType: string;
};
export type SetLightDto = {
    state: boolean;
};
export type SetPrintSpeedDto = {
    level: number;
};
export type AmsTray = {
    brand?: string;
    color?: string;
    empty: boolean;
    id: number;
    kValue?: number;
    loaded: boolean;
    material?: string;
    nozzleTempMax?: number;
    nozzleTempMin?: number;
    remaining?: number;
    trayInfoIdx?: string;
};
export type AmsUnit = {
    drying: boolean;
    dryingTime: number;
    humidity: number;
    id: number;
    supportsDrying: boolean;
    temperature: number;
    trays: AmsTray[];
};
export type Temperature = {
    targetTemperature: number;
    temperature: number;
};
export type ChamberStatus = {
    controllable: boolean;
    targetTemperature: number;
    temperature: number;
};
export type PrinterError = {
    cancelled: boolean;
    code: string;
    message?: string;
    summary: string;
};
export type FanStatus = {
    aux: number;
    chamber: number;
    part: number;
};
export type PrinterStatus = {
    ams: AmsUnit[];
    buildPlate: Temperature;
    chamber: ChamberStatus;
    chamberLight: boolean;
    error?: PrinterError;
    externalSpool?: AmsTray;
    fans: FanStatus;
    fileName?: string;
    nozzle: Temperature;
    progress: number;
    speedLevel?: number;
    stage?: number;
    state: string;
    timeRemaining?: number;
};
export type PrinterStatusEventDto = {
    ams: AmsUnit[];
    buildPlate: Temperature;
    chamber: ChamberStatus;
    chamberLight: boolean;
    error?: PrinterError;
    externalSpool?: AmsTray;
    fans: FanStatus;
    fileName?: string;
    nozzle: Temperature;
    progress: number;
    serial: string;
    speedLevel?: number;
    stage?: number;
    state: string;
    timeRemaining?: number;
};
export type LiveEvents = {
    "printer.status": PrinterStatusEventDto;
};
export function login(loginDto: LoginDto, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 200;
        data: UserDto;
    } | {
        status: number;
        data: Problem;
    }>("/api/auth/login", oazapfts.json({
        ...opts,
        method: "POST",
        body: loginDto
    })));
}
export function logout({ session }: {
    session?: string;
} = {}, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 204;
    } | {
        status: number;
        data: Problem;
    }>("/api/auth/logout", {
        ...opts,
        method: "POST"
    }));
}
export function getCurrentUser(opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 200;
        data: UserDto;
    } | {
        status: number;
        data: Problem;
    }>("/api/auth/me", {
        ...opts
    }));
}
export function getSetupStatus(opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 200;
        data: SetupStatusDto;
    } | {
        status: number;
        data: Problem;
    }>("/api/auth/setup", {
        ...opts
    }));
}
export function setup(createUserDto: CreateUserDto, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 200;
        data: UserDto;
    } | {
        status: number;
        data: Problem;
    }>("/api/auth/setup", oazapfts.json({
        ...opts,
        method: "POST",
        body: createUserDto
    })));
}
export function getFilaments(opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 200;
        data: Filament[];
    } | {
        status: number;
        data: Problem;
    }>("/api/filament", {
        ...opts
    }));
}
export function getPrinterNotificationSettings(deviceId: string, serial: string, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 200;
        data: NotificationSettingsDto;
    } | {
        status: number;
        data: Problem;
    }>(`/api/notifications/settings/${encodeURIComponent(deviceId)}/${encodeURIComponent(serial)}`, {
        ...opts
    }));
}
export function updatePrinterNotificationSettings(deviceId: string, serial: string, updateNotificationSettingsDto: UpdateNotificationSettingsDto, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 200;
        data: NotificationSettingsDto;
    } | {
        status: number;
        data: Problem;
    }>(`/api/notifications/settings/${encodeURIComponent(deviceId)}/${encodeURIComponent(serial)}`, oazapfts.json({
        ...opts,
        method: "PUT",
        body: updateNotificationSettingsDto
    })));
}
export function subscribeNotifications(pushSubscriptionDto: PushSubscriptionDto, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 204;
    } | {
        status: number;
        data: Problem;
    }>("/api/notifications/subscribe", oazapfts.json({
        ...opts,
        method: "POST",
        body: pushSubscriptionDto
    })));
}
export function testNotification(testNotificationDto: TestNotificationDto, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 204;
    } | {
        status: number;
        data: Problem;
    }>("/api/notifications/test", oazapfts.json({
        ...opts,
        method: "POST",
        body: testNotificationDto
    })));
}
export function unsubscribeNotifications(unsubscribeDto: UnsubscribeDto, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 204;
    } | {
        status: number;
        data: Problem;
    }>("/api/notifications/unsubscribe", oazapfts.json({
        ...opts,
        method: "POST",
        body: unsubscribeDto
    })));
}
export function getVapidConfig(opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 200;
        data: VapidDto;
    } | {
        status: number;
        data: Problem;
    }>("/api/notifications/vapid", {
        ...opts
    }));
}
export function getPrinters(opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 200;
        data: Printer[];
    } | {
        status: number;
        data: Problem;
    }>("/api/printer", {
        ...opts
    }));
}
export function createPrinter(createPrinterDto: CreatePrinterDto, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 201;
        data: Printer;
    } | {
        status: number;
        data: Problem;
    }>("/api/printer", oazapfts.json({
        ...opts,
        method: "PUT",
        body: createPrinterDto
    })));
}
export function deletePrinter(serial: string, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 204;
    } | {
        status: number;
        data: Problem;
    }>(`/api/printer/${encodeURIComponent(serial)}`, {
        ...opts,
        method: "DELETE"
    }));
}
export function updatePrinter(serial: string, updatePrinterDto?: UpdatePrinterDto, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 200;
        data: Printer;
    } | {
        status: number;
        data: Problem;
    }>(`/api/printer/${encodeURIComponent(serial)}`, oazapfts.json({
        ...opts,
        method: "PATCH",
        body: updatePrinterDto
    })));
}
export function startDrying(serial: string, amsId: number, startDryingDto: StartDryingDto, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 204;
    } | {
        status: number;
        data: Problem;
    }>(`/api/printer/${encodeURIComponent(serial)}/ams/${encodeURIComponent(amsId)}/dry`, oazapfts.json({
        ...opts,
        method: "POST",
        body: startDryingDto
    })));
}
export function stopDrying(serial: string, amsId: number, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 204;
    } | {
        status: number;
        data: Problem;
    }>(`/api/printer/${encodeURIComponent(serial)}/ams/${encodeURIComponent(amsId)}/dry/stop`, {
        ...opts,
        method: "POST"
    }));
}
export function setFan(serial: string, setFanDto: SetFanDto, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 204;
    } | {
        status: number;
        data: Problem;
    }>(`/api/printer/${encodeURIComponent(serial)}/fan`, oazapfts.json({
        ...opts,
        method: "POST",
        body: setFanDto
    })));
}
export function setFilament(serial: string, setFilamentDto: SetFilamentDto, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 204;
    } | {
        status: number;
        data: Problem;
    }>(`/api/printer/${encodeURIComponent(serial)}/filament`, oazapfts.json({
        ...opts,
        method: "POST",
        body: setFilamentDto
    })));
}
export function setLight(serial: string, setLightDto: SetLightDto, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 204;
    } | {
        status: number;
        data: Problem;
    }>(`/api/printer/${encodeURIComponent(serial)}/light`, oazapfts.json({
        ...opts,
        method: "POST",
        body: setLightDto
    })));
}
export function pausePrint(serial: string, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 204;
    } | {
        status: number;
        data: Problem;
    }>(`/api/printer/${encodeURIComponent(serial)}/pause`, {
        ...opts,
        method: "POST"
    }));
}
export function resumePrint(serial: string, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 204;
    } | {
        status: number;
        data: Problem;
    }>(`/api/printer/${encodeURIComponent(serial)}/resume`, {
        ...opts,
        method: "POST"
    }));
}
export function setPrintSpeed(serial: string, setPrintSpeedDto: SetPrintSpeedDto, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 204;
    } | {
        status: number;
        data: Problem;
    }>(`/api/printer/${encodeURIComponent(serial)}/speed`, oazapfts.json({
        ...opts,
        method: "POST",
        body: setPrintSpeedDto
    })));
}
export function getPrinterStatus(serial: string, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 200;
        data: PrinterStatus;
    } | {
        status: number;
        data: Problem;
    }>(`/api/printer/${encodeURIComponent(serial)}/status`, {
        ...opts
    }));
}
export function stopPrint(serial: string, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 204;
    } | {
        status: number;
        data: Problem;
    }>(`/api/printer/${encodeURIComponent(serial)}/stop`, {
        ...opts,
        method: "POST"
    }));
}
export function unloadMaterial(serial: string, amsId: number, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 204;
    } | {
        status: number;
        data: Problem;
    }>(`/api/printer/${encodeURIComponent(serial)}/unload/${encodeURIComponent(amsId)}`, {
        ...opts,
        method: "POST"
    }));
}
export function getUsers(opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 200;
        data: UserDto[];
    } | {
        status: number;
        data: Problem;
    }>("/api/users", {
        ...opts
    }));
}
export function createUser(createUserDto: CreateUserDto, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 201;
        data: UserDto;
    } | {
        status: number;
        data: Problem;
    }>("/api/users", oazapfts.json({
        ...opts,
        method: "POST",
        body: createUserDto
    })));
}
export function deleteUser(id: string, opts?: Oazapfts.RequestOpts) {
    return oazapfts.ok(oazapfts.fetchJson<{
        status: 204;
    } | {
        status: number;
        data: Problem;
    }>(`/api/users/${encodeURIComponent(id)}`, {
        ...opts,
        method: "DELETE"
    }));
}
