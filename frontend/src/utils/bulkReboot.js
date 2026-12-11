// Combines the server's per-host send result with what each agent answered.
// tone: "ok" | "pending" | "error"
export function summarizeBulkReboot(results, statuses) {
	return (results ?? []).map((r) => {
		const name = r.name || r.hostId;
		const base = { hostId: r.hostId, name };
		if (r.state === "not_found")
			return { ...base, label: "Host not found", tone: "error" };
		if (r.state === "offline")
			return { ...base, label: "Offline, not sent", tone: "error" };
		if (r.state !== "sent")
			return { ...base, label: "Send failed", tone: "error" };

		const reply = statuses?.[r.hostId];
		if (reply?.status === "refused") {
			return {
				...base,
				label: `Refused: ${reply.message || "no reason given"}`,
				tone: "error",
			};
		}
		if (reply?.status === "accepted")
			return { ...base, label: "Accepted, rebooting", tone: "ok" };
		return { ...base, label: "Sent, waiting for agent", tone: "pending" };
	});
}
