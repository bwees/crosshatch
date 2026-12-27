import {
	getPrinters,
	type LiveEvents,
	type Printer,
	type PrinterStatus,
	type PrinterStatusEventDto
} from '$lib/sdk';
import { io, type Socket } from 'socket.io-client';
import { SvelteMap } from 'svelte/reactivity';

type ServerEvents = { [Name in keyof LiveEvents]: (data: LiveEvents[Name]) => void };
type ClientEvents = { 'printer.replay': () => void };

class PrinterManager {
	private stateSocket?: Socket<ServerEvents, ClientEvents>;
	private initialized = false;

	printers: Map<string, Printer> = new SvelteMap();
	printerState: Map<string, PrinterStatus> = new SvelteMap();

	async refreshPrinters() {
		const printers = await getPrinters();
		this.printers.clear();
		for (const printer of printers) {
			this.printers.set(printer.serial, printer);
		}
	}

	async initialize() {
		if (this.initialized) return;
		this.initialized = true;

		await this.refreshPrinters();

		const socket: Socket<ServerEvents, ClientEvents> = io({
			path: '/api/ws',
			transports: ['websocket']
		});
		this.stateSocket = socket;

		socket.on('connect', () => {
			console.log('Connected:', socket.id);
			socket.emit('printer.replay');
		});

		socket.on('printer.status', (data) => this.handleMqttReport(data));
	}

	private handleMqttReport(data: PrinterStatusEventDto) {
		this.printerState.set(data.serial, data);
	}

	reset() {
		this.stateSocket?.disconnect();
		this.stateSocket = undefined;
		this.initialized = false;
		this.printers.clear();
		this.printerState.clear();
	}
}

export const printerManager = new PrinterManager();
