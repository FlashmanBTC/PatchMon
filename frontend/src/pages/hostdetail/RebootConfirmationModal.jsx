import { Power } from "lucide-react";
import ModalPortal from "../../components/ui/ModalPortal";

const RebootConfirmationModal = ({
	host,
	isOpen,
	onClose,
	onConfirm,
	isLoading,
}) => {
	if (!isOpen || !host) return null;

	const modal = (
		<div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-[120]">
			<div className="bg-white dark:bg-secondary-800 rounded-lg p-6 w-full max-w-md">
				<div className="flex items-center gap-3 mb-4">
					<div className="w-10 h-10 bg-warning-100 dark:bg-warning-900 rounded-full flex items-center justify-center">
						<Power className="h-5 w-5 text-warning-600 dark:text-warning-400" />
					</div>
					<h3 className="text-lg font-semibold text-secondary-900 dark:text-white">
						Reboot Host
					</h3>
				</div>
				<p className="mb-6 text-secondary-700 dark:text-white">
					Reboot <span className="font-semibold">"{host.friendly_name}"</span>{" "}
					now? Running services on the host will be interrupted.
				</p>
				<div className="flex justify-end gap-3">
					<button
						type="button"
						onClick={onClose}
						disabled={isLoading}
						className="btn-outline"
					>
						Cancel
					</button>
					<button
						type="button"
						onClick={onConfirm}
						disabled={isLoading}
						className="btn-danger"
					>
						{isLoading ? "Sending..." : "Reboot"}
					</button>
				</div>
			</div>
		</div>
	);

	return <ModalPortal>{modal}</ModalPortal>;
};

export default RebootConfirmationModal;
