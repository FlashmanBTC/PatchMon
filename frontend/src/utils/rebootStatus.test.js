import { describe, expect, it } from "vitest";
import { rebootStatus } from "./rebootStatus";

const T0 = Date.parse("2026-12-11T10:00:00Z");

describe("rebootStatus", () => {
	it("is idle when no reboot was requested", () => {
		expect(rebootStatus({ requestedAt: null, bootTime: null, now: T0 })).toBe(
			"idle",
		);
	});

	it("is pending shortly after the request", () => {
		expect(
			rebootStatus({
				requestedAt: T0,
				bootTime: "2026-12-01T08:00:00Z",
				now: T0 + 30_000,
			}),
		).toBe("pending");
	});

	it("times out when boot_time never changes", () => {
		expect(
			rebootStatus({
				requestedAt: T0,
				bootTime: "2026-12-01T08:00:00Z",
				now: T0 + 121_000,
			}),
		).toBe("timeout");
	});

	it("is done once boot_time is newer than the request", () => {
		expect(
			rebootStatus({
				requestedAt: T0,
				bootTime: "2026-12-11T10:01:00Z",
				now: T0 + 90_000,
			}),
		).toBe("done");
	});

	it("is done even after the timeout window when boot_time is newer", () => {
		expect(
			rebootStatus({
				requestedAt: T0,
				bootTime: "2026-12-11T10:05:00Z",
				now: T0 + 600_000,
			}),
		).toBe("done");
	});

	it("honours a custom timeout", () => {
		expect(
			rebootStatus({
				requestedAt: T0,
				bootTime: null,
				now: T0 + 11_000,
				timeoutMs: 10_000,
			}),
		).toBe("timeout");
	});

	it("is refused when the agent refused", () => {
		expect(
			rebootStatus({
				requestedAt: T0,
				bootTime: "2026-12-01T08:00:00Z",
				now: T0 + 5_000,
				agentStatus: "refused",
			}),
		).toBe("refused");
	});

	it("stays refused after the timeout window", () => {
		expect(
			rebootStatus({
				requestedAt: T0,
				bootTime: "2026-12-01T08:00:00Z",
				now: T0 + 300_000,
				agentStatus: "refused",
			}),
		).toBe("refused");
	});

	it("is rebooting while the agent accepted and the host is still down", () => {
		expect(
			rebootStatus({
				requestedAt: T0,
				bootTime: "2026-12-01T08:00:00Z",
				now: T0 + 180_000,
				agentStatus: "accepted",
			}),
		).toBe("rebooting");
	});

	it("times out after 10 minutes of waiting for an accepted reboot", () => {
		expect(
			rebootStatus({
				requestedAt: T0,
				bootTime: "2026-12-01T08:00:00Z",
				now: T0 + 601_000,
				agentStatus: "accepted",
			}),
		).toBe("timeout");
	});

	it("is done when boot_time is newer, even if refused was stored earlier", () => {
		expect(
			rebootStatus({
				requestedAt: T0,
				bootTime: "2026-12-11T10:01:00Z",
				now: T0 + 90_000,
				agentStatus: "refused",
			}),
		).toBe("done");
	});

	it("behaves as before while the agent only confirmed the request", () => {
		expect(
			rebootStatus({
				requestedAt: T0,
				bootTime: null,
				now: T0 + 30_000,
				agentStatus: "requested",
			}),
		).toBe("pending");
	});
});
