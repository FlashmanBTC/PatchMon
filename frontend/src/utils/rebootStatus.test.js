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
});
