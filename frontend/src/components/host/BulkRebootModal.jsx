import { useMutation, useQuery } from "@tanstack/react-query";
import { Power } from "lucide-react";
import { useMemo } from "react";
import { adminHostsAPI } from "../../utils/api";
import { summarizeBulkReboot } from "../../utils/bulkReboot";
import ModalPortal from "../ui/ModalPortal";

const TONE_CLASS = {
	ok: "text-success-600 dark:text-success-400",
	pending: "text-secondary-600 dark:text-white/80",
	error: "text-danger-600 dark:text-danger-400",
};

// Confirms a reboot of the selected hosts, then shows each host's outcome.
const BulkRebootModal = ({ hosts, onClose }) => {
	const hostIds = useMemo(() => hosts.map((h) => h.id), [hosts]);

	const rebootMutation = useMutation({
		mutationFn: () => adminHostsAPI.rebootBulk(hostIds).then((res) => res.data),
	});
	const results = rebootMutation.data?.results;

	// Poll the agents' answers for up to two minutes after sending.
	const { data: statuses } = useQuery({
		queryKey: ["bulk-reboot-status", hostIds],
		queryFn: () =>
			adminHostsAPI.rebootBulkStatus(hostIds).then((res) => res.data.statuses),
		enabled: !!results,
		refetchInterval: (query) => {
			const rows = summarizeBulkReboot(results, query.state.data);
			const waiting = rows.some((r) => r.tone === "pending");
			const age = Date.now() - (query.state.dataUpdatedAt || 0);
			return waiting && age < 120000 ? 3000 : false;
		},
	});

	const rows = summarizeBulkReboot(results, statuses);
	const names = hosts.map((h) => h.friendly_name || h.id);

	return (
		<ModalPortal>
			<div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-[120]">
				<div className="bg-white dark:bg-secondary-800 rounded-lg p-6 w-full max-w-lg">
					<div className="flex items-center gap-3 mb-4">
						<div className="w-10 h-10 bg-warning-100 dark:bg-warning-900 rounded-full flex items-center justify-center">
							<Power className="h-5 w-5 text-warning-600 dark:text-warning-400" />
						</div>
						<h3 className="text-lg font-semibold text-secondary-900 dark:text-white">
							Reboot {hosts.length} host{hosts.length !== 1 ? "s" : ""}
						</h3>
					</div>

					{!results ? (
						<>
							<p className="mb-3 text-secondary-700 dark:text-white">
								These hosts will be rebooted now. Running services on them will
								be interrupted.
							</p>
							<ul className="mb-4 max-h-48 overflow-y-auto text-sm text-secondary-700 dark:text-white/90 list-disc pl-5">
								{names.map((n) => (
									<li key={n}>{n}</li>
								))}
							</ul>
							{rebootMutation.isError && (
								<p className="mb-3 text-sm text-danger-600 dark:text-danger-400">
									{rebootMutation.error.response?.data?.error ||
										"Failed to request reboot"}
								</p>
							)}
							<div className="flex justify-end gap-3">
								<button
									type="button"
									onClick={onClose}
									disabled={rebootMutation.isPending}
									className="btn-outline"
								>
									Cancel
								</button>
								<button
									type="button"
									onClick={() => rebootMutation.mutate()}
									disabled={rebootMutation.isPending}
									className="btn-danger"
								>
									{rebootMutation.isPending ? "Sending..." : "Reboot"}
								</button>
							</div>
						</>
					) : (
						<>
							<ul className="mb-4 max-h-64 overflow-y-auto divide-y divide-secondary-200 dark:divide-secondary-700 text-sm">
								{rows.map((r) => (
									<li
										key={r.hostId}
										className="flex justify-between gap-3 py-1.5"
									>
										<span className="text-secondary-800 dark:text-white">
											{r.name}
										</span>
										<span className={TONE_CLASS[r.tone]}>{r.label}</span>
									</li>
								))}
							</ul>
							<div className="flex justify-end">
								<button type="button" onClick={onClose} className="btn-outline">
									Close
								</button>
							</div>
						</>
					)}
				</div>
			</div>
		</ModalPortal>
	);
};

export default BulkRebootModal;
