// "idle" | "pending" | "rebooting" | "refused" | "done" | "timeout"
// agentStatus is what the agent reported: "requested" (nothing yet) | "accepted" | "refused".
// A reboot counts as done once the host reports a newer boot_time.
const ACCEPTED_TIMEOUT_MS = 600_000;

export function rebootStatus({
	requestedAt,
	bootTime,
	now,
	timeoutMs = 120_000,
	agentStatus,
}) {
	if (requestedAt == null) return "idle";
	const booted = bootTime ? Date.parse(bootTime) : Number.NaN;
	if (booted > requestedAt) return "done";
	if (agentStatus === "refused") return "refused";
	if (agentStatus === "accepted") {
		return now - requestedAt < ACCEPTED_TIMEOUT_MS ? "rebooting" : "timeout";
	}
	return now - requestedAt < timeoutMs ? "pending" : "timeout";
}
