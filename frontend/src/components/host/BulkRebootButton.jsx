import { Power } from "lucide-react";
import { useAuth } from "../../contexts/AuthContext";

// Bulk-bar button; hidden for users without the patching permission.
const BulkRebootButton = ({ onClick }) => {
	const { canManagePatching } = useAuth();
	if (!canManagePatching()) return null;
	return (
		<button
			type="button"
			onClick={onClick}
			className="btn-outline flex items-center gap-1.5 sm:gap-2 px-3 sm:px-4 py-2 min-h-[44px] text-xs sm:text-sm"
			title="Reboot selected hosts"
		>
			<Power className="h-4 w-4 flex-shrink-0" />
			<span>Reboot</span>
		</button>
	);
};

export default BulkRebootButton;
