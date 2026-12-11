import { describe, expect, it } from "vitest";
import { summarizeBulkReboot } from "./bulkReboot";

const row = (rows, id) => rows.find((r) => r.hostId === id);

describe("summarizeBulkReboot", () => {
	const results = [
		{ hostId: "a", name: "alpha", state: "sent" },
		{ hostId: "b", name: "bravo", state: "sent" },
		{ hostId: "c", name: "charlie", state: "sent" },
		{ hostId: "d", name: "delta", state: "offline" },
		{ hostId: "e", name: "", state: "not_found" },
		{ hostId: "f", name: "foxtrot", state: "error" },
	];
	const statuses = {
		a: { status: "accepted", message: "Reboot started" },
		b: { status: "refused", message: "reboot is not enabled" },
		c: { status: "requested", message: "" },
	};

	it("marks an accepted host as ok", () => {
		expect(row(summarizeBulkReboot(results, statuses), "a")).toMatchObject({
			name: "alpha",
			label: "Accepted, rebooting",
			tone: "ok",
		});
	});

	it("shows the agent's reason for a refusal", () => {
		expect(row(summarizeBulkReboot(results, statuses), "b")).toMatchObject({
			label: "Refused: reboot is not enabled",
			tone: "error",
		});
	});

	it("waits for the agent while only the request was sent", () => {
		expect(row(summarizeBulkReboot(results, statuses), "c")).toMatchObject({
			label: "Sent, waiting for agent",
			tone: "pending",
		});
	});

	it("treats a sent host without any stored status as pending", () => {
		const rows = summarizeBulkReboot(results, {});
		expect(row(rows, "a").tone).toBe("pending");
	});

	it("reports offline, not found and send errors as errors", () => {
		const rows = summarizeBulkReboot(results, statuses);
		expect(row(rows, "d")).toMatchObject({
			label: "Offline, not sent",
			tone: "error",
		});
		expect(row(rows, "e")).toMatchObject({
			name: "e",
			label: "Host not found",
			tone: "error",
		});
		expect(row(rows, "f")).toMatchObject({
			label: "Send failed",
			tone: "error",
		});
	});

	it("handles missing inputs", () => {
		expect(summarizeBulkReboot(undefined, undefined)).toEqual([]);
	});
});
