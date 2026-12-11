// "idle" | "pending" | "done" | "timeout"
// The agent sends no reply, so a reboot counts as done once the host reports a newer boot_time.
export function rebootStatus({
	requestedAt,
	bootTime,
	now,
	timeoutMs = 120_000,
}) {
	if (requestedAt == null) return "idle";
	const booted = bootTime ? Date.parse(bootTime) : Number.NaN;
	if (booted > requestedAt) return "done";
	return now - requestedAt < timeoutMs ? "pending" : "timeout";
}
