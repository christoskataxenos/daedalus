export function formatDate(dateInput: string | number | Date | null | undefined): string {
	if (!dateInput) return '—';
	const d = new Date(dateInput);
	if (isNaN(d.getTime())) return '—';
	const day = String(d.getDate()).padStart(2, '0');
	const month = String(d.getMonth() + 1).padStart(2, '0');
	const year = d.getFullYear();
	return `${day}/${month}/${year}`;
}

export function formatDateTime(dateInput: string | number | Date | null | undefined): string {
	if (!dateInput) return '—';
	const d = new Date(dateInput);
	if (isNaN(d.getTime())) return '—';
	const day = String(d.getDate()).padStart(2, '0');
	const month = String(d.getMonth() + 1).padStart(2, '0');
	const year = d.getFullYear();
	const hours = String(d.getHours()).padStart(2, '0');
	const minutes = String(d.getMinutes()).padStart(2, '0');
	const seconds = String(d.getSeconds()).padStart(2, '0');
	return `${day}/${month}/${year} ${hours}:${minutes}:${seconds}`;
}
